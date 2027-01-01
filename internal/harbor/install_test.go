package harbor

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type roundFunc func(*http.Request) (*http.Response, error)

func (f roundFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func respond(code int, b string) (*http.Response, error) {
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(b)), Header: http.Header{}}, nil
}
func routes(t *testing.T, serve roundFunc) {
	t.Helper()
	before := http.DefaultTransport
	http.DefaultTransport = serve
	t.Cleanup(func() { http.DefaultTransport = before })
}
func TestDirectoryFiltersAndCache(t *testing.T) {
	h := mockHome(t)
	ctx := testContext(t)
	online := true
	routes(t, func(r *http.Request) (*http.Response, error) {
		if !online {
			return respond(503, "")
		}
		if r.URL.Host == "api.github.com" {
			return respond(200, `{"stargazers_count":11,"license":{"spdx_id":"MIT"}}`)
		}
		if r.URL.Host != "registry.modelcontextprotocol.io" || r.URL.Query().Get("version") != "latest" {
			return respond(400, "")
		}
		name := r.URL.Query().Get("search")
		return respond(200, fmt.Sprintf(`{"metadata":{"nextCursor":"more"},"servers":[
   {"server":{"name":"old","version":"1"},"_meta":{"io.modelcontextprotocol.registry/official":{"status":"active","isLatest":false}}},
   {"server":{"name":"gone"},"_meta":{"io.modelcontextprotocol.registry/official":{"status":"deleted","isLatest":true}}},
   {"server":{"name":%q,"repository":{"url":"https://github.com/harbor-test/example"},"stars":42,"version":"2"},"_meta":{"io.modelcontextprotocol.registry/official":{"status":"active","isLatest":true}}}]}`, name))
	})
	p, e := h.Search(ctx, "official", "search", "cursor", false)
	check(t, e)
	if len(p.Items) != 1 || p.Items[0].Stars != nil || p.Cursor != "more" {
		t.Fatal(p)
	}
	ranked, e := h.Search(ctx, "official", "", "", true)
	check(t, e)
	if len(ranked.Items) == 0 || *ranked.Items[0].Stars != 11 || ranked.Items[0].License != "MIT" {
		t.Fatal("rank metadata")
	}
	online = false
	cached, e := h.Search(ctx, "official", "search", "cursor", false)
	check(t, e)
	if !cached.Cached {
		t.Fatal("missing cache")
	}
	_, e = h.Search(ctx, "official", "other", "", false)
	verifyCode(t, e, "upstream")
	_, e = h.Search(ctx, "none", "other", "", false)
	verifyCode(t, e, "invalid")
	_, e = popular(ctx, h.sources["official"])
	verifyCode(t, e, "noRank")
	for _, tc := range []struct {
		status int
		data   string
		code   string
	}{{403, "", "rate"}, {503, "", "upstream"}, {200, "invalid", "format"}} {
		client := &http.Client{Transport: roundFunc(func(*http.Request) (*http.Response, error) { return respond(tc.status, tc.data) })}
		verifyCode(t, fetchJSON(ctx, client, "https://example.org", new(any)), tc.code)
	}
}
func TestRequirements(t *testing.T) {
	ctx := testContext(t)
	cli := &http.Client{Transport: roundFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "pypi.org" {
			return respond(200, `{"info":{"requires_python":">=3.10","version":"1.2.3"}}`)
		}
		return respond(200, `{"bin":"run.js","version":"1.2.3","engines":{"node":">=18"},"license":"MIT","os":["!freebsd"]}`)
	})}
	for _, tc := range []struct {
		kind, name, version string
		valid               bool
	}{
		{"npm", "@test/ok", "1.2.3", true}, {"npm", "--help", "1.2.3", false}, {"pypi", "python-item", "1.2.3", true}, {"oci", "mcp/example", "stable", true}, {"oci", "docker.io/example", "latest", false}, {"npm", "x", "../../evil", false}, {"other", "x", "1.2.3", false},
	} {
		p := Package{Kind: tc.kind, Name: tc.name, Version: tc.version}
		if p.valid() != tc.valid {
			t.Fatal(tc)
		}
		m, e := metadata(ctx, cli, p, false)
		if !tc.valid {
			verifyCode(t, e, "package")
			continue
		}
		check(t, e)
		if !strings.HasPrefix(m.Source, "https://") {
			t.Fatal(m)
		}
		_, e = metadata(ctx, cli, p, true)
		if p.Kind == "oci" {
			verifyCode(t, e, "manual")
		} else {
			check(t, e)
		}
		s := testLocal()
		s.ID = newID()
		s.Command = ""
		s.Package = &p
		plan := buildInstall(ctx, t.TempDir(), s, m, nil)
		if len(plan.Issues) == 0 {
			t.Fatal("missing dependencies")
		}
		_, e = p.launch(t.TempDir(), s)
		verifyCode(t, e, "reinstall")
		p.Slot = newID()
		_, _ = p.launch(t.TempDir(), s)
	}
	if fits(">=19", "v18.0.0") || !fits(">=3.9, <4", "Python 3.12.0") || !fits("", "v1") || fits(">=20", "unreadable") {
		t.Fatal("engine")
	}
	if supportsOS([]string{"!win32"}, "win32") || !supportsOS([]string{"!freebsd"}, "linux") || !supportsOS(nil, "darwin") {
		t.Fatal("platform")
	}
}
func TestManagedEntryAndCleanup(t *testing.T) {
	root := t.TempDir()
	s := testLocal()
	s.ID = newID()
	pkg := Package{Kind: "npm", Name: "harbor-local", Version: "1.0.0", Slot: newID()}
	dir := pkg.dir(root, s.ID)
	pkgPath := filepath.Join(dir, "node_modules", pkg.Name)
	file := filepath.Join(pkgPath, "package.json")
	run := filepath.Join(pkgPath, "run.js")
	writeTest(t, run, []byte("// local package"))
	for _, raw := range []string{`{"bin":"run.js"}`, `{"bin":{"cli":"run.js"}}`} {
		writeTest(t, file, []byte(raw))
		path, e := npmEntry(dir, pkg.Name, "")
		check(t, e)
		if path != run {
			t.Fatal(path)
		}
	}
	writeTest(t, file, []byte(`{"bin":"../outside.js"}`))
	_, e := npmEntry(dir, pkg.Name, "")
	verifyCode(t, e, "entry")
	writeTest(t, file, []byte("invalid"))
	_, e = npmEntry(dir, pkg.Name, "")
	verifyCode(t, e, "package")
	verifyCode(t, cleanupPackage(root, "../../", ""), "invalid")
	check(t, cleanupPackage(root, s.ID, ""))
	if _, e = os.Stat(file); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
func TestApprovalAndInstalledUpdate(t *testing.T) {
	temporaryRuntimeHome(t)
	// Use a real offline npm install of a test package authored here. No third-party
	// scripts, clients or network services are used for this test.
	if _, e := resolve("npm"); e != nil {
		t.Skip("npm required")
	}
	h := mockHome(t)
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	routes(t, func(r *http.Request) (*http.Response, error) {
		v := "1.2.3"
		if strings.HasSuffix(r.URL.Path, "latest") || strings.HasSuffix(r.URL.Path, "1.2.4") {
			v = "1.2.4"
		}
		return respond(200, fmt.Sprintf(`{"version":%q,"bin":"index.js","engines":{"node":">=18"}}`, v))
	})
	s := testLocal()
	s.Command = ""
	s.Args = nil
	s.Package = &Package{Kind: "npm", Name: "harbor-test-local", Version: "1.2.3"}
	plan, e := h.Prepare(ctx, s)
	check(t, e)
	if len(plan.Issues) > 0 || !strings.Contains(string(encode(plan.Commands)), "--ignore-scripts") {
		t.Fatal(plan.Issues)
	}
	_, e = h.Install(ctx, plan.Token, false)
	verifyCode(t, e, "confirm")
	local := t.TempDir()
	writeTest(t, filepath.Join(local, "package.json"), []byte(`{"name":"harbor-test-local","version":"1.2.3","bin":"index.js"}`))
	writeTest(t, filepath.Join(local, "index.js"), []byte(`process.stdout.write("ready")`))
	job := h.installs[plan.Token]
	c, e := resolve("npm", "install", "--prefix", plan.Folder, "--no-audit", "--no-fund", "--install-links", "--offline", "--ignore-scripts", local)
	check(t, e)
	job.plan.Commands = []Command{c}
	h.installs[plan.Token] = job
	saved, e := h.Install(ctx, plan.Token, true)
	check(t, e)
	_, e = h.Install(ctx, plan.Token, true)
	verifyCode(t, e, "drift")
	exe, e := commandFor(saved, h.v.path)
	check(t, e)
	out, e := exe.process(ctx, nil).Output()
	check(t, e)
	if string(out) != "ready" {
		t.Fatal("package entry")
	}
	issues := h.Updates(ctx)
	if len(issues) > 0 || h.status[saved.ID].Update != "1.2.4" {
		t.Fatal("update detection")
	}
	saved.Package.Version = "1.2.4"
	upgrade, e := h.Prepare(ctx, saved)
	check(t, e)
	bad := h.installs[upgrade.Token]
	bad.plan.Commands = []Command{{File: "no-such-package-processor"}}
	h.installs[upgrade.Token] = bad
	_, e = h.Install(ctx, upgrade.Token, true)
	verifyCode(t, e, "installFailed")
	if h.d.active().server(saved.ID).Package.Version != "1.2.3" {
		t.Fatal("failed update replaced active package")
	}
	check(t, h.Remove(saved.ID, true))
	if _, e := os.Stat(plan.Folder); !os.IsNotExist(e) {
		t.Fatal("left install behind")
	}
}
func TestLiveRegistry(t *testing.T) {
	if os.Getenv("HARBOR_LIVE") != "1" {
		t.Skip("opt-in public metadata smoke test")
	}
	ctx := t.Context()
	page, e := Official{publicClient()}.Search(ctx, "io.github.modelcontextprotocol/server-filesystem", "")
	check(t, e)
	if len(page.Items) == 0 || len(page.Items[0].Packages) == 0 {
		t.Fatal("no registry data")
	}
	item := page.Items[0]
	p := item.Packages[0]
	meta, e := metadata(ctx, publicClient(), Package{Kind: p.Type, Name: p.Identifier, Version: p.Version}, false)
	check(t, e)
	t.Logf("registry=%s name=%s version=%s package=%s engine=%s", page.Source, item.Name, item.Version, p.Identifier, meta.Engine)
}
