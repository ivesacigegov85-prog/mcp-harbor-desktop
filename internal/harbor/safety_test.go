package harbor

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
)

func TestMigrationChecklist(t *testing.T) {
	f := Migration{Name: "Move", Format: "mcp-harbor/1", From: "other", Servers: []Server{testRemote(), testLocal(), BuiltIn("clock")}}
	f.Servers[0].Vars = []Variable{{Name: "Authorization", Required: true}}
	f.Servers[1].Command = "other-path"
	for _, kind := range []string{"npm", "pypi", "oci"} {
		f.Servers = append(f.Servers, Server{Name: kind, Key: kind, Transport: "stdio", Package: &Package{Kind: kind, Name: "tool", Version: "1.2.3"}})
	}
	local := testLocal()
	local.Key = "node-probe"
	f.Servers = append(f.Servers, local)
	h := mockHome(t)
	before := h.d.Active
	preview := h.Dispatch(t.Context(), "import", string(encode(Request{Input: string(encode(f))})))
	if preview.Error != "" {
		t.Fatal(preview.Error)
	}
	r := preview.Value.(MigrationPreview)
	if h.d.Active != before || len(r.Servers) != len(f.Servers) {
		t.Fatal("preview must not mutate the catalog")
	}
	for i, expected := range []string{"missing", "reviewPath", "", "reinstall", "reinstall", "reinstall"} {
		notes := r.Checks[r.Servers[i].ID]
		if expected != "" && !slices.Contains(notes, expected) {
			t.Fatal(i, notes)
		}
	}
}

func TestManagedChildCleanup(t *testing.T) {
	exe, err := os.Executable()
	check(t, err)
	cmd := Command{File: exe, Args: []string{"--test-idle", "worker"}}.process(t.Context(), nil)
	reader, writer, err := os.Pipe()
	check(t, err)
	defer reader.Close()
	defer writer.Close()
	cmd.Stdout = writer
	trigger, err := cmd.StdinPipe()
	check(t, err)
	check(t, cmd.Start())
	release := trackTree(cmd)
	check(t, writer.Close())
	_, err = trigger.Write([]byte{1})
	check(t, err)
	_ = trigger.Close()
	// The descendant can only start after the leader has been placed in its
	// job. Observe readiness and EOF on the inherited pipe. Windows can report
	// exit code zero when the final job handle closes.
	var marker [1]byte
	_, err = io.ReadFull(reader, marker[:])
	release()
	check(t, err)
	if marker[0] != 'R' {
		t.Fatal("descendant never started")
	}
	done := make(chan error, 1)
	go func() { _, e := reader.Read(marker[:]); _ = cmd.Wait(); done <- e }()
	select {
	case e := <-done:
		if e != io.EOF {
			t.Fatal("pipe still active after closing job", e)
		}
	case <-time.After(4 * time.Second):
		_ = cmd.Process.Kill()
		_ = reader.Close()
		<-done
		t.Fatal("worker did not stop with its job")
	}
}
func TestDoctorGuards(t *testing.T) {
	h := mockHome(t)
	s := h.d.active().Servers[0]
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if h.checkServer(ctx, s).Problem != "notChecked" {
		t.Fatal("launched outside time budget")
	}
	s.Review = true
	if h.checkServer(t.Context(), s).Problem != "review" {
		t.Fatal("launched without review")
	}
	s.Review = false
	s.Legacy = true
	if h.checkServer(t.Context(), s).Problem != "drift" {
		t.Fatal("launched stale config")
	}
	for _, id := range []string{"clock", "text"} {
		add := BuiltIn(id)
		add.ID = ""
		_, e := h.Save(add, true)
		check(t, e)
	}
	report, e := h.Doctor(t.Context(), nil, true)
	check(t, e)
	if len(report.Results) != 3 {
		t.Fatal("incomplete results")
	}
	rev := h.d.Revision
	for i, row := range report.Results {
		if row.ID != h.d.active().Servers[i].ID || row.Problem != "" || !row.HasTools {
			t.Fatal("ordered diagnostic failed", row)
		}
	}
	report, e = h.Doctor(t.Context(), []string{s.ID}, true)
	check(t, e)
	if len(report.Results) != 1 || len(h.running) != 0 || rev != h.d.Revision {
		t.Fatal("unnecessary mutation or open session")
	}
}
func TestSecretLauncher(t *testing.T) {
	h := mockHome(t)
	id := h.d.active().Servers[0].ID
	verifyCode(t, launch(h.d, h.v.path, newID()), "unknown")
	verifyCode(t, RunBuiltIn("unknown"), "invalid")
	s := h.d.active().server(id)
	s.Review = true
	verifyCode(t, launch(h.d, h.v.path, id), "review")
	file, err := os.Executable()
	check(t, err)
	*s = Server{ID: id, Name: "Local", Key: "local", Transport: "stdio", Command: file, Args: []string{"--test-binding", "value"}, Vars: []Variable{{Name: "HARBOR_BIND_TEST", Value: "ephemeral"}}}
	check(t, launch(h.d, h.v.path, id))
	s.Vars[0].Value = ""
	verifyCode(t, launch(h.d, h.v.path, id), "exited")
	s.Command = "not-a-harbor-command"
	verifyCode(t, launch(h.d, h.v.path, id), "dependency")
}
func TestScopedHeadersAndRedirects(t *testing.T) {
	original, _ := url.Parse("https://docs.example.com/mcp")
	var seen int
	transport := &scopedTransport{origin: original, vars: []Variable{{Name: "X-Test", Value: "confined"}}, transport: roundFunc(func(r *http.Request) (*http.Response, error) {
		seen++
		if r.Header.Get("X-Test") != "confined" {
			t.Fatal("header not sent")
		}
		return respond(200, "{}")
	})}
	req, _ := http.NewRequest("GET", original.String(), nil)
	resp, e := transport.RoundTrip(req)
	check(t, e)
	resp.Body.Close()
	if req.Header.Get("X-Test") != "" {
		t.Fatal("modified original request")
	}
	for _, v := range []string{"https://other.example.com/mcp", "http://docs.example.com/", "https://usr@docs.example.com/mcp"} {
		r, _ := http.NewRequest("GET", v, nil)
		_, e := transport.RoundTrip(r)
		verifyCode(t, e, "url")
	}
	if seen != 1 || noRedirect(nil, nil) != http.ErrUseLastResponse {
		t.Fatal("origin changed")
	}
}

// Explicit opt-in. Only a fresh random test directory is ever bound to an OS
// credential. The key is removed by name after all handles have closed.
func TestSystemVault(t *testing.T) {
	if os.Getenv("HARBOR_KEYRING_TEST") != "1" {
		t.Skip("opt-in operating system credentials test")
	}
	root := t.TempDir()
	home := os.Getenv("HOME")
	for _, name := range []string{"APPDATA", "XDG_CONFIG_HOME", "HOME", "USERPROFILE", "CODEX_HOME", "CLAUDE_CONFIG_DIR", "COPILOT_HOME"} {
		t.Setenv(name, root)
	}
	dir, e := DataDir()
	check(t, e)
	rel, e := filepath.Rel(root, dir)
	if e != nil || !filepath.IsLocal(rel) || filepath.Base(dir) != Product {
		t.Fatal("unscoped test path")
	}
	open, run := Open, RunLauncher
	if runtime.GOOS == "darwin" {
		// The security tool follows HOME when locating the user keychain.
		// Point the app and its adapters at the fixture explicitly so we never
		// create files in the system home or depend on an empty login keychain.
		t.Setenv("HOME", home)
		open = func() (*Hub, error) {
			return newHub(dir, systemKeys{}, Adapters(root, filepath.Dir(dir), os.Getenv))
		}
		run = func(id string) error { return runLauncherAt(dir, id) }
	}
	k := "local-" + digest([]byte(filepath.Clean(dir)))[:24]
	if _, e = keyring.Get(Product, k); e != keyring.ErrNotFound {
		t.Fatal("temporary credential already present or keyring unavailable")
	}
	h, e := open()
	check(t, e)
	defer func() { check(t, keyring.Delete(Product, k)) }()
	defer h.Close()
	file, e := os.Executable()
	check(t, e)
	s, e := h.Save(Server{Name: "Real launcher", Key: "launch", Transport: "stdio", Command: file, Args: []string{"--test-binding", "value"}, Vars: []Variable{{Name: "HARBOR_BIND_TEST", Value: "ephemeral"}}}, true)
	check(t, e)
	check(t, run(s.ID))
	h.Close()
	reopened, e := open()
	check(t, e)
	defer reopened.Close()
	state, e := reopened.View()
	check(t, e)
	raw := testRead(t, filepath.Join(dir, "harbor.db"))
	if bytes.Contains(raw, []byte("ephemeral")) || strings.Contains(string(encode(state)), "ephemeral") {
		t.Fatal("plaintext credential")
	}
	check(t, run(s.ID))
	t.Log("Native credential round trip and --launch binding verified on", runtime.GOOS)
}
