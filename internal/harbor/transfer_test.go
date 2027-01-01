package harbor

import (
	"bytes"
	"crypto/sha256"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Source and destination are real, independent SQLite catalogs. The checked-in
// transfer is a Windows x64 export containing only our bundled server and one
// public listing ID. Importing it never resolves that listing.
func TestCrossPlatformTransfer(t *testing.T) {
	src := mockHome(t)
	check(t, src.Bookmark(src.d.Active, "official", "io.github.modelcontextprotocol/server-filesystem", true))
	raw, err := src.Export()
	check(t, err)
	if os.Getenv("HARBOR_WRITE_TRANSFER") == "1" && platformID() == "windows/amd64" {
		check(t, os.WriteFile(filepath.Join("..", "..", "build", "portable-profile.json"), append(raw, '\n'), 0600))
		return
	}
	data := bytes.TrimSpace(testRead(t, filepath.Join("testdata", "portable-profile.json")))
	if !bytes.Equal(bytes.Replace(raw, []byte(platformID()), []byte("windows/amd64"), 1), data) {
		t.Fatal("cross-platform export drift")
	}
	dest := mockHome(t)
	before := dest.d.Active
	preview, err := dest.Import(data, false)
	check(t, err)
	if dest.d.Active != before || len(preview.Servers) != 1 || len(previewMigration(preview).Checks) != 0 || !preview.Servers[0].Review {
		t.Fatal("import preview was not inert")
	}
	f, err := dest.Import(data, true)
	check(t, err)
	s := f.Servers[0]
	if dest.d.Active == before || len(dest.d.active().Saved) != 1 || !s.Review || s.ID == src.d.active().Servers[0].ID {
		t.Fatal("save state or review boundary")
	}
	_, err = dest.Run(t.Context(), s.ID, "start", false)
	verifyCode(t, err, "review")
	info, err := dest.Run(t.Context(), s.ID, "start", true)
	check(t, err)
	if len(info.Tools) != 4 {
		t.Fatal("tool list")
	}
	r, err := dest.Call(t.Context(), Call{ID: s.ID, Kind: "tool", Name: "text_stats", Input: `{"text":"Harbor · 港湾"}`, Confirmed: true})
	check(t, err)
	if r.Failed || !strings.Contains(r.Body, "characters") {
		t.Fatal("migrated tool failed")
	}
	t.Logf("Windows export %x -> %s, explicit review, wishlist, %s tools/call passed", sha256.Sum256(data), platformID(), info.Protocol)
	for _, raw := range []string{`"format": "prior", "format":`, `"format":null,"format":`} {
		duplicate := bytes.Replace(data, []byte(`"format":`), []byte(raw), 1)
		_, err = dest.Import(duplicate, true)
		verifyCode(t, err, "format")
	}
}

func TestPackageRuntimeLimits(t *testing.T) {
	ctx := testContext(t)
	cli := &http.Client{Transport: roundFunc(func(r *http.Request) (*http.Response, error) {
		return respond(200, `{"version":"1.2.3","bin":"cli.js","cpu":["x64","!arm64"],"os":"!freebsd","engines":{"node":">=20","npm":">=10"}}`)
	})}
	s := testLocal()
	s.Command = ""
	s.ID = newID()
	s.Package = &Package{Kind: "npm", Name: "harbor-local", Version: "1.2.3", Slot: newID()}
	meta, err := metadata(ctx, cli, *s.Package, false)
	check(t, err)
	if len(meta.Platforms) != 1 || len(meta.Architectures) != 2 || meta.NpmEngine != ">=10" {
		t.Fatal("runtime metadata")
	}
	runtimes := []Runtime{{Name: "node", Available: true, Version: "v24.0.0", Arch: "arm64"}, {Name: "npm", Available: true, Version: "9.0.0"}}
	bad := buildInstall(ctx, t.TempDir(), s, meta, runtimes)
	if !slices.Contains(bad.Issues, "engine") || !slices.Contains(bad.Issues, "architecture") {
		t.Fatal(bad.Issues)
	}
	runtimes[0].Arch = "x64"
	runtimes[1].Version = "11.1.2"
	ok := buildInstall(ctx, t.TempDir(), s, meta, runtimes)
	if slices.Contains(ok.Issues, "engine") || slices.Contains(ok.Issues, "architecture") {
		t.Fatal(ok.Issues)
	}
	if _, err := locate("node"); err == nil {
		run := probe(ctx, "node")
		if !run.Available || run.Arch == "" || !strings.HasPrefix(run.Version, "v") {
			t.Fatal("node architecture detection")
		}
		t.Log("Node.js", run.Version, run.Arch)
	}
}

func TestInstallRefusesRedirectedDirectory(t *testing.T) {
	h := mockHome(t)
	job := queued(t, h)
	out := t.TempDir()
	if err := os.Symlink(out, filepath.Join(h.v.path, "packages")); err != nil {
		t.Skip("symlinks require platform permission")
	}
	_, err := h.Install(t.Context(), job.plan.Token, true)
	verifyCode(t, err, "unsafePath")
	items, err := os.ReadDir(out)
	check(t, err)
	if len(items) != 0 {
		t.Fatal("unexpected external write")
	}
}
