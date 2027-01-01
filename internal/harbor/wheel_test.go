package harbor

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Write our own minimal wheel. Its console script delegates stdio to the same
// executable and protocol server used by the desktop. No package index is used.
func writeTestWheel(t *testing.T) string {
	t.Helper()
	const info = "harbor_wheel_fixture-1.0.0.dist-info/"
	name := filepath.Join(t.TempDir(), "harbor_wheel_fixture-1.0.0-py3-none-any.whl")
	file, e := os.Create(name)
	check(t, e)
	archive := zip.NewWriter(file)
	var record strings.Builder
	add := func(path, contents string) {
		f, e := archive.Create(path)
		check(t, e)
		_, e = io.WriteString(f, contents)
		check(t, e)
		sum := sha256.Sum256([]byte(contents))
		fmt.Fprintf(&record, "%s,sha256=%s,%d\n", path, base64.RawURLEncoding.EncodeToString(sum[:]), len(contents))
	}
	add(info+"WHEEL", "Wheel-Version: 1.0\nGenerator: harbor-local-check\nRoot-Is-Purelib: true\nTag: py3-none-any\n")
	add(info+"METADATA", "Metadata-Version: 2.1\nName: harbor-wheel-fixture\nVersion: 1.0.0\n\nSelf-contained local installation check.\n")
	add(info+"entry_points.txt", "[console_scripts]\nharbor-wheel-check = harbor_wheel_fixture:run\n")
	add("harbor_wheel_fixture.py", "import subprocess, sys\n\ndef run():\n    return subprocess.call([sys.argv[1], '--builtin', 'toolbox'])\n")
	add(info+"RECORD", record.String()+info+"RECORD,,\n")
	check(t, archive.Close())
	check(t, file.Close())
	return name
}

func TestPythonLocalWheel(t *testing.T) {
	if os.Getenv("HARBOR_PYTHON_TEST") != "1" {
		t.Skip("opt-in local wheel and virtual environment check")
	}
	temporaryRuntimeHome(t)
	h := mockHome(t)
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	routes(t, func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "pypi.org" || r.URL.Path != "/pypi/harbor-wheel-fixture/1.0.0/json" {
			return respond(404, "")
		}
		return respond(200, `{"info":{"version":"1.0.0","requires_python":">=3.9"}}`)
	})
	exe, e := os.Executable()
	check(t, e)
	s := testLocal()
	s.Command = ""
	s.Args = []string{exe}
	s.Package = &Package{Kind: "pypi", Name: "harbor-wheel-fixture", Version: "1.0.0", Entry: "harbor-wheel-check"}
	plan, e := h.Prepare(ctx, s)
	check(t, e)
	if len(plan.Issues) > 0 || len(plan.Commands) != 2 {
		t.Fatal("local Python with venv or uv required", plan.Issues)
	}
	_, e = h.Install(ctx, plan.Token, false)
	verifyCode(t, e, "confirm")
	job := h.installs[plan.Token]
	cmd := &job.plan.Commands[1]
	if !slices.Contains(cmd.Args, "--only-binary") || !slices.Contains(cmd.Args, "harbor-wheel-fixture==1.0.0") {
		t.Fatal("wheel-only pinned install required")
	}
	// Keep the resolver, target, tool and virtual environment. Replace the
	// public index with a local path so the process can only install our wheel.
	wheel := writeTestWheel(t)
	if slices.Contains(cmd.Args, "--default-index") {
		cmd.Args = []string{"pip", "install", "--offline", "--no-index", "--no-deps", "--python", venvBin(plan.Folder, "python"), wheel}
	} else {
		cmd.Args = []string{"-m", "pip", "--isolated", "install", "--disable-pip-version-check", "--no-index", "--no-deps", wheel}
	}
	h.installs[plan.Token] = job
	saved, e := h.Install(ctx, plan.Token, true)
	check(t, e)
	_, e = h.Run(ctx, saved.ID, "start", false)
	verifyCode(t, e, "confirm")
	inspection, e := h.Run(ctx, saved.ID, "start", true)
	check(t, e)
	if len(inspection.Tools) != 4 || len(inspection.Resources) != 1 || len(inspection.Prompts) != 1 {
		t.Fatal("unexpected wheel command capabilities")
	}
	_, e = h.Run(ctx, saved.ID, "stop", false)
	check(t, e)
	check(t, h.Remove(saved.ID, true))
	if _, e := os.Stat(plan.Folder); !os.IsNotExist(e) {
		t.Fatal("virtual environment not removed")
	}
	t.Logf("Local wheel, virtual environment, MCP discovery and removal passed. Protocol %s, %d tools.", inspection.Protocol, len(inspection.Tools))
}
