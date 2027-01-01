package harbor

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The package belongs to this project. Its only entry point forwards stdio
// to the actual built-in MCP toolbox in the Go test binary. npm runs offline
// with no third-party package, lifecycle script or dependency.
func TestOfflineLibraryLifecycle(t *testing.T) {
	temporaryRuntimeHome(t)
	if _, e := resolve("npm"); e != nil {
		t.Skip("npm is required for the offline fixture")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Second)
	defer cancel()
	exe, e := os.Executable()
	check(t, e)
	routes(t, func(req *http.Request) (*http.Response, error) {
		ver := "1.0.1"
		if strings.HasSuffix(req.URL.Path, "1.0.0") {
			ver = "1.0.0"
		}
		return respond(200, fmt.Sprintf(`{"version":%q,"bin":"index.cjs","engines":{"node":">=18"}}`, ver))
	})
	h := mockHome(t)
	local := testLocal()
	local.Command = ""
	local.Args = nil
	local.Package = &Package{Kind: "npm", Name: "harbor-offline-toolbox", Version: "1.0.0"}
	install := func(h *Hub, item Server) Server {
		t.Helper()
		p, e := h.Prepare(ctx, item)
		check(t, e)
		if len(p.Issues) > 0 || p.Token == "" {
			t.Fatal(p.Issues)
		}
		dir := t.TempDir()
		writeTest(t, filepath.Join(dir, "package.json"), encode(Object{"name": item.Package.Name, "version": item.Package.Version, "bin": "index.cjs"}))
		writeTest(t, filepath.Join(dir, "index.cjs"), []byte(`const child = require('node:child_process').spawn(`+string(encode(exe))+`,['--builtin','toolbox'],{stdio:'inherit',windowsHide:true});child.on('exit',code=>process.exit(code??1));`))
		cmd, e := resolve("npm", "install", "--prefix", p.Folder, "--no-audit", "--no-fund", "--install-links", "--offline", "--ignore-scripts", dir)
		check(t, e)
		prepared := h.installs[p.Token]
		prepared.plan.Commands = []Command{cmd}
		h.installs[p.Token] = prepared
		_, e = h.Install(ctx, p.Token, false)
		verifyCode(t, e, "confirm")
		if _, e = os.Stat(p.Folder); !os.IsNotExist(e) {
			t.Fatal("installed before approval")
		}
		saved, e := h.Install(ctx, p.Token, true)
		check(t, e)
		t.Log("npm offline install", saved.Package.Version)
		return saved
	}
	probe := func(h *Hub, s Server) {
		t.Helper()
		info, e := h.Run(ctx, s.ID, "start", true)
		check(t, e)
		if len(info.Tools) != 4 {
			t.Fatal("tool discovery")
		}
		res, e := h.Call(ctx, Call{ID: s.ID, Kind: "tool", Name: "text_stats", Input: `{"text":"Harbor"}`, Confirmed: true})
		check(t, e)
		if res.Failed || !strings.Contains(res.Body, "characters") {
			t.Fatal("real tool did not respond")
		}
		_, e = h.Run(ctx, s.ID, "stop", true)
		check(t, e)
		t.Log("MCP handshake and text_stats call", info.Protocol)
	}
	first := install(h, local)
	probe(h, first)
	if len(h.Updates(ctx)) != 0 || h.status[first.ID].Update != "1.0.1" {
		t.Fatal("update lookup")
	}
	update := clone(first)
	update.Package.Version = "1.0.1"
	second := install(h, update)
	if first.ID != second.ID || first.Package.Slot == second.Package.Slot {
		t.Fatal("update did not isolate slots")
	}
	probe(h, second)
	check(t, h.Rollback(second.ID, true))
	current := h.d.active().server(first.ID)
	if current.Package.Slot != first.Package.Slot || current.Package.Version != "1.0.0" {
		t.Fatal("old version not restored")
	}
	probe(h, *current)
	raw, e := h.Export()
	check(t, e)
	dest := mockHome(t)
	_, e = dest.Import(raw, true)
	check(t, e)
	migrated := dest.d.active().Servers[1]
	if !migrated.Review || migrated.Package.Slot != "" {
		t.Fatal("approval or install path crossed profiles")
	}
	_, e = dest.Run(ctx, migrated.ID, "start", false)
	verifyCode(t, e, "review")
	reinstalled := install(dest, migrated)
	probe(dest, reinstalled)
	for _, p := range []struct {
		h  *Hub
		id string
	}{{h, first.ID}, {dest, reinstalled.ID}} {
		check(t, p.h.Remove(p.id, true))
		if _, e = os.Stat(filepath.Join(p.h.v.path, "packages", p.id)); !os.IsNotExist(e) {
			t.Fatal("managed files left behind")
		}
	}
	t.Log("upgrade, verified rollback, export, fresh catalog, reapproval and uninstall passed")
}
