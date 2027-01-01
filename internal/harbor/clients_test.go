package harbor

import (
	"bytes"
	"github.com/zalando/go-keyring"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type testStore map[string]string

func (k testStore) Get(_, name string) (string, error) {
	v, ok := k[name]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return v, nil
}
func (k testStore) Set(_, name, value string) error { k[name] = value; return nil }
func mockHome(t *testing.T) *Hub {
	t.Helper()
	root := t.TempDir()
	a := Adapters(root, filepath.Join(root, "config"), func(string) string { return "" })
	h, e := newHub(filepath.Join(root, "data"), testStore{}, a)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(h.Close)
	return h
}
func writeTest(t *testing.T, path string, raw []byte) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, raw, 0600); e != nil {
		t.Fatal(e)
	}
}
func testRead(t *testing.T, path string) []byte {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func verifyCode(t *testing.T, e error, code string) {
	t.Helper()
	if e == nil || e.Error() != code {
		t.Fatalf("got %v, want %s", e, code)
	}
}
func check(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func testLocal() Server {
	return Server{Key: "my_local", Name: "My local", Command: "node", Args: []string{"/data/entry.mjs", "two words"}, Transport: "stdio"}
}
func testRemote() Server {
	return Server{Key: "docs", Name: "Docs", URL: "https://example.org/mcp", Transport: "http"}
}
func TestConfigRoundTrip(t *testing.T) {
	h := mockHome(t)
	s := testLocal()
	s.Vars = []Variable{{Name: "SERVICE_KEY", Value: "credential-in-an-encrypted-record", Required: true}}
	saved, e := h.Save(s, true)
	check(t, e)
	ids := []string{h.d.active().Servers[0].ID, saved.ID}
	targets := []string{}
	originals := map[string][]byte{}
	for _, a := range h.clients {
		raw := []byte(`{"apiKey":"private-existing-value","prefs":{"number":184467440737095516166},"mcpServers":{"existing":{"command":"ok"}}}`)
		if a.Format == "toml" {
			raw = []byte("# preserve this\r\nmodel = 'a'\r\n[mcp_servers]\r\n[mcp_servers.existing]\r\ncommand = 'ok'\r\n")
		}
		if a.Format == "jsonc" {
			raw = []byte("{\r\n // preserved comment\r\n \"servers\": {\"existing\": {\"command\":\"ok\"},},\r\n}")
		}
		original := append(bytes.Clone(bom), raw...)
		originals[a.ID] = original
		writeTest(t, a.Path, original)
		targets = append(targets, a.ID)
	}
	for _, c := range h.Clients() {
		if !c.Detected || !c.Exists || c.Problem != "" || len(c.Keys) != 1 {
			t.Fatalf("invalid detection %s %#v", c.ID, c.Keys)
		}
	}
	plan, e := h.Sync(ids, targets, "")
	check(t, e)
	if !plan.Ready || len(plan.Changes) != 7 {
		t.Fatalf("bad preview %#v", plan.Changes)
	}
	for _, secret := range []string{"private-existing-value", s.Vars[0].Value} {
		if strings.Contains(string(encode(plan)), secret) {
			t.Fatal("private data in diff")
		}
	}
	for _, a := range h.clients {
		if !bytes.Equal(testRead(t, a.Path), originals[a.ID]) {
			t.Fatal("preview wrote file")
		}
	}
	_, e = h.Sync(ids, targets, plan.Token)
	check(t, e)
	for _, a := range h.clients {
		b := testRead(t, a.Path)
		if bytes.Contains(b, []byte(s.Vars[0].Value)) || !bytes.Contains(b, []byte("--launch")) {
			t.Fatal("launcher")
		}
		if a.Format == "jsonc" && !bytes.Contains(b, []byte("preserved comment")) {
			t.Fatal("lost comment")
		}
		o, e := a.decode(b)
		check(t, e)
		if len(o[a.Root].(Object)) != 3 {
			t.Fatal("bad count")
		}
	}
	again, e := h.Sync(ids, targets, "")
	check(t, e)
	if again.Ready {
		t.Fatal("not idempotent")
	}
	backups, e := h.Backups()
	check(t, e)
	if len(backups) != 7 {
		t.Fatal("backups", len(backups))
	}
	for _, b := range backups {
		if b.Data != nil {
			t.Fatal("raw backup in UI")
		}
		check(t, h.Restore(b.ID, true))
		if !bytes.Equal(testRead(t, b.Path), originals[b.Client]) {
			t.Fatal("not exact", b.Client)
		}
	}
	bs, e := h.Backups()
	check(t, e)
	if len(bs) != 0 {
		t.Fatal("already restored")
	}
}
func TestConflictsAndDrift(t *testing.T) {
	h := mockHome(t)
	id := h.d.active().Servers[0].ID
	a := h.clients[1]
	preview := func() Plan { p, e := h.Sync([]string{id}, []string{a.ID}, ""); check(t, e); return p }
	apply := func(p Plan) error { _, e := h.Sync([]string{id}, []string{a.ID}, p.Token); return e }
	p := preview()
	writeTest(t, a.Path, []byte(`{"keep":true}`))
	verifyCode(t, apply(p), "drift")
	for _, raw := range []string{`{"mcpServers":[]}`, `{`, `null`, `{"mcpServers":{},"mcpServers":{}}`, `{"mcpServers":{"harbor-toolbox":{"command":"user-owned"}}}`} {
		writeTest(t, a.Path, []byte(raw))
		if preview().Ready {
			t.Fatal("overwritable invalid document")
		}
	}
	check(t, os.Remove(a.Path))
	check(t, apply(preview()))
	backups, e := h.Backups()
	check(t, e)
	after := testRead(t, a.Path)
	writeTest(t, a.Path, []byte("{}"))
	verifyCode(t, h.Restore(backups[0].ID, true), "drift")
	writeTest(t, a.Path, after)
	verifyCode(t, h.Restore(backups[0].ID, false), "confirm")
	check(t, h.Restore(backups[0].ID, true))
	if _, e := os.Stat(a.Path); !os.IsNotExist(e) {
		t.Fatal("new file still exists")
	}
	for _, a := range h.clients {
		for _, trans := range []string{"stdio", "http", "sse"} {
			s := testRemote()
			s.Transport = trans
			if trans == "stdio" {
				s = testLocal()
			}
			s.ID = newID()
			obj, e := a.entry(s)
			if a.ID == "desktop" && trans != "stdio" || a.ID == "codex" && trans == "sse" {
				verifyCode(t, e, "unsupported")
				continue
			}
			check(t, e)
			if a.ID == "vscode-local" && trans == "sse" && obj["type"] != "http" {
				t.Fatal("editor should fall back to SSE without rewriting the entry")
			}
			if a.ID == "vscode" && trans == "sse" && obj["type"] != "sse" {
				t.Fatal("native Copilot config needs explicit SSE")
			}
			if a.ID == "gemini" && trans == "sse" && (obj["type"] != "sse" || obj["url"] == nil) {
				t.Fatal("Gemini CLI defaults untyped URLs to HTTP")
			}
			if a.ID == "gemini" && trans == "http" && obj["httpUrl"] == nil {
				t.Fatal("wrong transport")
			}
			if trans == "stdio" && obj["command"] != "node" {
				t.Fatal("command")
			}
			if trans != "stdio" {
				s.Vars = []Variable{{Name: "Authorization", Value: "hidden"}}
				_, e = a.entry(s)
				verifyCode(t, e, "remoteSecret")
			}
		}
	}
}
func TestMultiFilePreflight(t *testing.T) {
	h := mockHome(t)
	v := h.d.active().Servers[0]
	paths := []string{"codex", "cursor"}
	writeTest(t, h.clients[3].Path, []byte("bad"))
	p, e := h.Sync([]string{v.ID}, paths, "")
	check(t, e)
	if p.Ready {
		t.Fatal("failed to detect bad config")
	}
	_, e = h.Sync([]string{v.ID}, paths, p.Token)
	verifyCode(t, e, "conflict")
	if _, e = os.Stat(h.clients[0].Path); !os.IsNotExist(e) {
		t.Fatal("partial write")
	}
}
