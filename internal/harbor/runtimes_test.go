package harbor

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Keep package-manager configuration and caches inside the test home.
func temporaryRuntimeHome(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(k, root)
	}
}

func checkRuntimeToolbox(t *testing.T, ctx context.Context, s Server, root string) {
	t.Helper()
	peer, e := connect(ctx, s, root)
	check(t, e)
	defer peer.close()
	caps, e := peer.inspect(ctx, true)
	check(t, e)
	if len(caps.Tools) != 4 || len(caps.Resources) != 1 || len(caps.Prompts) != 1 {
		t.Fatal("missing toolbox capabilities")
	}
	r, e := peer.call(ctx, caps, Call{Kind: "tool", Name: "text_stats", Input: `{"text":"Local tool"}`, Confirmed: true}, nil)
	check(t, e)
	if r.Failed {
		t.Fatal("tool failed")
	}
	t.Log("Connected to bundled Toolbox and called text_stats", caps.Protocol)
}

func TestUVXToolbox(t *testing.T) {
	if os.Getenv("HARBOR_UVX_TEST") != "1" {
		t.Skip("opt-in uvx with an offline wheel")
	}
	temporaryRuntimeHome(t)
	root := t.TempDir()
	exe, e := os.Executable()
	check(t, e)
	python, e := locate("python")
	check(t, e)
	ctx, cancel := context.WithTimeout(t.Context(), 55*time.Second)
	defer cancel()
	s := testLocal()
	s.ID = newID()
	s.Command = "uvx"
	s.Args = []string{"--offline", "--no-index", "--no-python-downloads", "--no-config", "--python", python, "--from", writeTestWheel(t), "harbor-wheel-check", exe}
	checkRuntimeToolbox(t, ctx, s, root)
}

// Exercise Docker locally on a disposable runner without pulling an image or
// sending a build context to an external service. The scratch image contains
// only the statically linked test executable built from this repository.
func TestDockerToolbox(t *testing.T) {
	if os.Getenv("HARBOR_DOCKER_TEST") != "1" {
		t.Skip("opt-in local scratch image on hosted Linux")
	}
	if runtime.GOOS != "linux" || os.Getenv("RUNNER_ENVIRONMENT") != "github-hosted" || os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("CGO_ENABLED") != "0" || os.Getenv("DOCKER_HOST") != "" || os.Getenv("DOCKER_CONTEXT") != "" {
		t.Fatal("requires a static executable and a local runner engine")
	}
	temporaryRuntimeHome(t)
	root := t.TempDir()
	exe, e := os.Executable()
	check(t, e)
	blob, e := os.ReadFile(exe)
	check(t, e)
	check(t, os.WriteFile(filepath.Join(root, "toolbox"), blob, 0755))
	writeTest(t, filepath.Join(root, "Dockerfile"), []byte("FROM scratch\nCOPY toolbox /toolbox\nENTRYPOINT [\"/toolbox\",\"--builtin\",\"toolbox\"]\n"))
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	p := &Package{Kind: "oci", Name: "harbor-qa/toolbox", Version: newID(), Slot: newID()}
	image := p.Name + ":" + p.Version
	build, e := resolve("docker", "build", "--network=none", "--pull=false", "--tag", image, root)
	check(t, e)
	check(t, runOwned(build.process(ctx, nil)))
	defer func() {
		clean, end := context.WithTimeout(context.Background(), 30*time.Second)
		defer end()
		remove, e := resolve("docker", "image", "rm", image)
		check(t, e)
		check(t, runOwned(remove.process(clean, nil)))
	}()
	s := testLocal()
	s.ID = newID()
	s.Command = ""
	s.Args = nil
	s.Package = p
	plan := buildInstall(ctx, root, s, Requirements{}, Runtimes(ctx))
	if len(plan.Issues) > 0 || len(plan.Commands) != 1 || plan.Commands[0].Args[0] != "pull" {
		t.Fatalf("docker runtime preflight: %v", plan.Issues)
	}
	// Do not execute the registry pull. The normal runtime launch always uses
	// --pull=never and removes its container after stdio closes.
	checkRuntimeToolbox(t, ctx, s, t.TempDir())
}

// Make npx resolve the project-owned executable from the server's own working
// directory. Both package installation and npx are forced offline.
func TestNPXToolbox(t *testing.T) {
	temporaryRuntimeHome(t)
	if _, e := resolve("npx"); e != nil {
		t.Skip("npx not available")
	}
	if _, e := resolve("npm"); e != nil {
		t.Skip("npm not available")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	root := t.TempDir()
	exe, e := os.Executable()
	check(t, e)
	s := testLocal()
	s.ID = newID()
	s.Command = "npx"
	s.Args = []string{"--offline", "--yes=false", "--", "harbor-npx-check"}
	local, err := workDir(root, s.ID)
	check(t, err)
	src := t.TempDir()
	writeTest(t, filepath.Join(src, "package.json"), encode(Object{"name": "harbor-npx-check", "version": "1.0.0", "bin": "index.cjs"}))
	writeTest(t, filepath.Join(src, "index.cjs"), []byte("#!/usr/bin/env node\n"+`const child = require('node:child_process').spawn(`+string(encode(exe))+`,['--builtin','toolbox'],{stdio:'inherit',windowsHide:true});child.on('exit',code=>process.exit(code??1));`))
	npm, err := resolve("npm", "install", "--prefix", local, "--no-audit", "--no-fund", "--install-links", "--offline", "--ignore-scripts", src)
	check(t, err)
	cmd := npm.process(ctx, nil)
	cmd.Dir = local
	check(t, runOwned(cmd))
	checkRuntimeToolbox(t, ctx, s, root)
}
