package harbor

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestCompensatingRestore(t *testing.T) {
	for _, exists := range []bool{false, true} {
		h := mockHome(t)
		// Two adapters resolve to the same target. The first succeeds and the second
		// detects a changed hash. Exercise the real write path and reverse the first.
		a, b := h.clients[1], h.clients[3]
		b.Path = a.Path
		h.clients = []Adapter{a, b}
		original := []byte(" \n\t {\"unrelated\":{\"keep\":true}}\n")
		if exists {
			writeTest(t, a.Path, original)
		}
		ids, clients := []string{h.d.active().Servers[0].ID}, []string{a.ID, b.ID}
		p, e := h.Sync(ids, clients, "")
		check(t, e)
		if !p.Ready || len(p.files) != 2 {
			t.Fatal("not prepared", p.Changes)
		}
		_, e = h.Sync(ids, clients, p.Token)
		verifyCode(t, e, "drift")
		bts, _, present, e := readConfig(a.Path)
		check(t, e)
		if present != exists || present && !bytes.Equal(bts, original) {
			t.Fatal("failed to compensate previous target")
		}
		backups, e := h.Backups()
		check(t, e)
		if len(backups) != 0 {
			t.Fatal("incorrect restore offered")
		}
	}
}
func TestJSONCEmptyRootAndComment(t *testing.T) {
	h := mockHome(t)
	a := h.clients[6]
	raw := []byte(" // header with braces {} 工作\n { \"keep\": 1, /* annotation */ }\n")
	data, _, e := a.merge(raw, true, h.d.active().Servers)
	check(t, e)
	if !bytes.Contains(data, []byte("工作")) || !bytes.Contains(data, []byte("annotation")) {
		t.Fatal("lost comments")
	}
}
func TestImportNormalizesOptionalArrays(t *testing.T) {
	bad := []byte(`{"name":"Personal","from":"os","format":"mcp-harbor/1","servers":null}`)
	_, e := readMigration(bad)
	verifyCode(t, e, "format")
	file := Migration{Name: "Personal", From: "os", Format: "mcp-harbor/1", Servers: []Server{testRemote()}}
	f, e := readMigration(encode(file))
	check(t, e)
	s := f.Servers[0]
	if s.Tags == nil || s.Args == nil || s.Vars == nil || !s.Review {
		t.Fatal("unsafe preview")
	}
}
func TestWorkingDirectories(t *testing.T) {
	dir := t.TempDir()
	for _, id := range []string{"", "../escape", "bad"} {
		_, e := workDir(dir, id)
		verifyCode(t, e, "invalid")
	}
	id := newID()
	first, e := workDir(dir, id)
	check(t, e)
	second, e := workDir(dir, id)
	check(t, e)
	if first != second || filepath.Dir(first) != filepath.Join(dir, "work") {
		t.Fatal("inconsistent working directory")
	}
	other := newID()
	writeTest(t, filepath.Join(dir, "work", other), nil)
	_, e = workDir(dir, other)
	verifyCode(t, e, "unsafePath")
}
func TestRefreshLive(t *testing.T) {
	h := mockHome(t)
	var failed atomic.Bool
	server := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return LocalServer("clock") }, &mcp.StreamableHTTPOptions{Stateless: true})
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failed.Load() {
			http.Error(w, "denied", 401)
			return
		}
		server.ServeHTTP(w, r)
	}))
	t.Cleanup(host.Close)
	s := testRemote()
	s.URL = host.URL
	s, e := h.Save(s, true)
	check(t, e)
	info, e := h.Run(t.Context(), s.ID, "start", true)
	check(t, e)
	peer := h.running[s.ID]
	if peer == nil {
		t.Fatal("missing session")
	}
	_, e = h.Run(t.Context(), s.ID, "restart", false)
	verifyCode(t, e, "confirm")
	if h.running[s.ID] != peer {
		t.Fatal("unapproved restart stopped server")
	}
	h.busy[s.ID] = true
	h.refreshLive(s.ID, peer)
	delete(h.busy, s.ID)
	revision := h.d.Revision
	h.refreshLive(s.ID, peer)
	after, e := h.Inspect(s.ID)
	check(t, e)
	if after.Checked < info.Checked || h.d.Revision != revision || len(after.Tools) != 1 {
		t.Fatal("invalid periodic check")
	}
	failed.Store(true)
	h.refreshLive(s.ID, peer)
	h.refreshLive(s.ID, peer)
	v, e := h.View()
	check(t, e)
	if st := v.Stats[s.ID]; st.State != "error" || st.Errors != 1 {
		t.Fatalf("lost connection not reflected: %+v", st)
	}
}
func TestCodexCLI(t *testing.T) {
	if os.Getenv("HARBOR_CODEX_TEST") != "1" {
		t.Skip("opt-in installed Codex CLI check")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	root := t.TempDir()
	dir := filepath.Join(root, ".codex")
	t.Setenv("CODEX_HOME", dir)
	h, e := newHub(filepath.Join(root, "data"), testStore{}, Adapters(root, root, os.Getenv))
	check(t, e)
	defer h.Close()
	remote := testRemote()
	remote.URL = "https://developers.openai.com/mcp"
	saved, e := h.Save(remote, true)
	check(t, e)
	ids, clients := []string{h.d.active().Servers[0].ID, saved.ID}, []string{"codex"}
	original := []byte("# keep\nmodel = 'example'\n")
	path := filepath.Join(dir, "config.toml")
	writeTest(t, path, original)
	p, e := h.Sync(ids, clients, "")
	check(t, e)
	_, e = h.Sync(ids, clients, p.Token)
	check(t, e)
	c, e := resolve("codex", "mcp", "list", "--json")
	check(t, e)
	cmd := c.process(ctx, []Variable{{Name: "CODEX_HOME", Value: dir}, {Name: "HOME", Value: root}, {Name: "USERPROFILE", Value: root}})
	cmd.Dir = root
	out, e := cmd.Output()
	check(t, e)
	var rows []struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(out, &rows) != nil || len(rows) != 2 || !strings.Contains(string(out), "harbor-toolbox") || !strings.Contains(string(out), remote.URL) {
		t.Fatal("unexpected CLI parse")
	}
	backups, e := h.Backups()
	check(t, e)
	if len(backups) != 1 {
		t.Fatal("no backup")
	}
	check(t, h.Restore(backups[0].ID, true))
	if !bytes.Equal(testRead(t, path), original) {
		t.Fatal("restore mismatch")
	}
	t.Log("Installed Codex CLI parsed stdio and Streamable HTTP. Exact restore passed.")
}
func TestLiveDocsMCP(t *testing.T) {
	if os.Getenv("HARBOR_LIVE") != "1" {
		t.Skip("opt-in OpenAI Docs MCP metadata test")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	s := testRemote()
	s.URL = "https://developers.openai.com/mcp"
	s.ID = newID()
	peer, e := connect(ctx, s, t.TempDir())
	check(t, e)
	defer peer.close()
	if len(peer.info.Tools) == 0 {
		t.Fatal("no tools")
	}
	t.Logf("remote OpenAI Docs MCP protocol=%s, tools=%d, list latency=%dms", peer.info.Protocol, len(peer.info.Tools), peer.info.MS)
}
