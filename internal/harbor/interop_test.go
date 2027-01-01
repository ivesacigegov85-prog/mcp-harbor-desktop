package harbor

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Built into the test executable only. Persist an allowlist of successfully
// handled method names, never parameters, headers, credentials or responses.
func tracedToolbox(path string) *mcp.Server {
	server := LocalServer("toolbox")
	server.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			result, err := next(ctx, method, req)
			if err == nil && slices.Contains([]string{"initialize", "notifications/initialized", "server/discover", "tools/list", "resources/list", "prompts/list", "ping"}, method) {
				log, e := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
				if e == nil {
					fmt.Fprintln(log, method)
					log.Close()
				}
			}
			return result, err
		}
	})
	return server
}

func qaRecorded(path string) string {
	b, _ := os.ReadFile(path)
	methods := strings.Fields(string(b))
	slices.Sort(methods)
	return strings.Join(slices.Compact(methods), ",")
}

func qaCodex(ctx context.Context, cmd Command, dir string, vars []Variable) (string, error) {
	child := cmd.process(ctx, vars)
	child.Dir = dir
	in, e := child.StdinPipe()
	if e != nil {
		return "", e
	}
	out, e := child.StdoutPipe()
	if e != nil {
		return "", e
	}
	if e = child.Start(); e != nil {
		return "", e
	}
	release := trackTree(child)
	defer release()
	defer func() { in.Close(); _ = child.Wait() }()
	rd := bufio.NewScanner(out)
	rd.Buffer(make([]byte, 8192), 4<<20)
	send := func(payload string) { fmt.Fprintln(in, payload) }
	send(`{"method":"initialize","id":1,"params":{"clientInfo":{"name":"harbor_qa","title":"Harbor verification","version":"1.0.0"},"capabilities":{"experimentalApi":true}}}`)
	for rd.Scan() {
		var res struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if json.Unmarshal(rd.Bytes(), &res) != nil {
			continue
		}
		if len(res.Error) > 0 {
			return "", fail("rpc")
		}
		switch res.ID {
		case 1:
			send(`{"method":"initialized","params":{}}`)
			send(`{"id":2,"method":"mcpServerStatus/list","params":{"detail":"full"}}`)
		case 2:
			return string(res.Result), nil
		}
	}
	return "", fail("noResponse")
}

func TestRealClient(t *testing.T) {
	targets := os.Getenv("HARBOR_QA_CLIENTS")
	if targets == "" {
		t.Skip("opt-in private client home and official executables")
	}
	for _, id := range strings.Split(targets, ",") {
		t.Run(id, func(t *testing.T) { checkOneClient(t, id, false) })
	}
}

// This test proves only signed-out application startup and preservation of
// the generated entries. It cannot certify authenticated MCP connections.
func TestSignedOutDesktop(t *testing.T) {
	if os.Getenv("HARBOR_QA_DESKTOP") == "" {
		t.Skip("opt-in signed-out app test on disposable Windows")
	}
	checkOneClient(t, "desktop", true)
}

func checkOneClient(t *testing.T, id string, signedOutProbe bool) {
	limit := 70 * time.Second
	if id == "vscode" {
		limit = 140 * time.Second
	}
	ctx, cancel := context.WithTimeout(t.Context(), limit)
	defer cancel()
	base := t.TempDir()
	home := filepath.Join(base, "QA home")
	dir := filepath.Join(home, "sandbox")
	config := filepath.Join(home, "config")
	for _, d := range []string{home, dir, config, filepath.Join(home, "temp"), filepath.Join(home, "local")} {
		check(t, os.MkdirAll(d, 0700))
	}
	if id == "vscode-local" && os.Getenv("HARBOR_QA_CODE_CLI") == "" {
		t.Fatal("a portable CLI entry point is required")
	}
	if id == "desktop" && (os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("RUNNER_ENVIRONMENT") != "github-hosted") {
		t.Fatal("GUI probes require a disposable hosted runner")
	}
	roots := map[string]string{
		"HOME": home, "USERPROFILE": home, "APPDATA": config, "LOCALAPPDATA": filepath.Join(home, "local"), "TMP": filepath.Join(home, "temp"), "TEMP": filepath.Join(home, "temp"), "TMPDIR": filepath.Join(home, "temp"),
		"CODEX_HOME": filepath.Join(home, ".codex"), "COPILOT_HOME": filepath.Join(home, ".copilot"), "CLAUDE_CONFIG_DIR": filepath.Join(home, ".claude"), "GEMINI_CLI_HOME": home, "XDG_CONFIG_HOME": config,
		"XDG_CACHE_HOME": filepath.Join(home, ".cache"), "XDG_DATA_HOME": filepath.Join(home, ".local", "share"), "CI": "1", "NO_COLOR": "1", "DISABLE_AUTOUPDATER": "1",
		"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "1", "DISABLE_TELEMETRY": "1", "GEMINI_CLI_NO_RELAUNCH": "true",
	}
	// Only the disposable directory containing our own local fixture is trusted.
	if id == "claude" {
		if bash := os.Getenv("HARBOR_QA_BASH"); bash != "" {
			roots["CLAUDE_CODE_GIT_BASH_PATH"] = bash
		}
	}
	if id == "gemini" {
		file := filepath.Join(home, ".gemini", "trustedFolders.json")
		roots["GEMINI_CLI_TRUSTED_FOLDERS_PATH"] = file
		writeTest(t, file, encode(map[string]string{dir: "TRUST_FOLDER"}))
	}
	if id == "desktop" {
		// Electron resolves Known Folders with the OS. The fresh, one-job VM
		// is the isolation boundary. Never open a pre-existing desktop profile.
		home, config = os.Getenv("USERPROFILE"), os.Getenv("APPDATA")
		if runtime.GOOS != "windows" || !filepath.IsAbs(home) || !filepath.IsAbs(config) {
			t.Fatal("missing disposable Windows profile")
		}
		for _, root := range []string{config, os.Getenv("LOCALAPPDATA")} {
			if _, err := os.Lstat(filepath.Join(root, "Claude")); !os.IsNotExist(err) {
				t.Fatal("expected a clean disposable VM")
			}
		}
		for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA"} {
			roots[k] = os.Getenv(k)
		}
	}
	adapters := Adapters(home, config, func(k string) string { return roots[k] })
	idx := slices.IndexFunc(adapters, func(a Adapter) bool { return a.ID == id })
	if idx < 0 {
		t.Fatal("unknown target")
	}
	a := adapters[idx]
	if rel, e := filepath.Rel(home, a.Path); e != nil || !filepath.IsLocal(rel) {
		t.Fatal("unscoped adapter path")
	}
	var vars []Variable
	for k, v := range roots {
		vars = append(vars, Variable{Name: k, Value: v})
	}
	tool, err := os.Executable()
	check(t, err)
	h, err := newHub(filepath.Join(base, "data"), testStore{}, []Adapter{a})
	check(t, err)
	defer h.Close()
	s := Server{Key: "probe-stdio", Name: "QA stdio", Transport: "stdio", Command: tool, Args: []string{"--qa-toolbox", filepath.Join(base, "stdio.methods")}}
	saved, err := h.Save(s, true)
	check(t, err)
	ids := []string{saved.ID}
	for _, transport := range a.Transports {
		if transport == "stdio" {
			continue
		}
		create := func(*http.Request) *mcp.Server { return tracedToolbox(filepath.Join(base, transport+".methods")) }
		var handler http.Handler = mcp.NewStreamableHTTPHandler(create, nil)
		if transport == "sse" {
			handler = mcp.NewSSEHandler(create, nil)
		}
		host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet || r.Method == http.MethodPost {
				t.Logf("%s listener received %s", transport, r.Method)
			}
			// Legacy servers only accept POST at the session URL advertised
			// by GET /sse. Allow auto-detecting clients to fall back.
			if transport == "sse" && r.Method == http.MethodPost && r.URL.RawQuery == "" {
				w.Header().Set("Allow", "GET")
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			handler.ServeHTTP(w, r)
		}))
		defer host.Close()
		item, err := h.Save(Server{Key: "probe-" + transport, Name: "QA " + transport, Transport: transport, URL: host.URL + "/" + map[string]string{"http": "mcp", "sse": "sse"}[transport]}, true)
		check(t, err)
		ids = append(ids, item.ID)
	}
	var before []byte
	if id == "claude" {
		before = encode(Object{"projects": Object{filepath.ToSlash(dir): Object{"hasTrustDialogAccepted": true}}})
		writeTest(t, a.Path, before)
	}
	plan, err := h.Sync(ids, []string{id}, "")
	check(t, err)
	if !plan.Ready {
		t.Fatal("invalid preview")
	}
	_, err = h.Sync(ids, []string{id}, plan.Token)
	check(t, err)
	after := testRead(t, a.Path)
	exe := os.Getenv("HARBOR_QA_" + strings.ToUpper(strings.ReplaceAll(id, "-", "_")))
	args := []string{"mcp", "list"}
	switch id {
	case "codex":
		exe = nonempty(exe, "codex")
		args = []string{"app-server"}
	case "gemini":
		if strings.HasSuffix(exe, ".js") {
			args = append([]string{exe}, args...)
			exe = "node"
		}
	case "cursor":
		args = []string{"mcp", "list"}
	case "desktop":
		args = []string{"--disable-gpu", "--disable-updates"}
	case "vscode-local":
		args = []string{"--user-data-dir", filepath.Dir(filepath.Dir(a.Path)), "--extensions-dir", filepath.Join(home, "extensions"), "--disable-telemetry", "--disable-updates", "--add-mcp", `{"name":"qa-append","command":"node","args":["--version"]}`}
		if cli := os.Getenv("HARBOR_QA_CODE_CLI"); cli != "" {
			args = append([]string{cli}, args...)
			vars = append(vars, Variable{Name: "ELECTRON_RUN_AS_NODE", Value: "1"})
		}
	}
	cmd, err := resolve(exe, args...)
	check(t, err)
	var output string
	loggedOut := false
	if id == "codex" {
		output, err = qaCodex(ctx, cmd, dir, vars)
	} else {
		child := cmd.process(ctx, vars)
		child.Dir = dir
		var logs bytes.Buffer
		child.Stdout = &logs
		child.Stderr = &logs
		if id == "desktop" {
			check(t, child.Start())
			closeJob := trackTree(child)
			for i := 0; i < 80; i++ {
				if strings.Contains(qaRecorded(filepath.Join(base, "stdio.methods")), "tools/list") {
					break
				}
				time.Sleep(500 * time.Millisecond)
			}
			closeJob()
			_ = child.Process.Kill()
			_ = child.Wait()
			t.Logf("desktop process exit code after test: %d", child.ProcessState.ExitCode())
			for _, root := range []string{config, os.Getenv("LOCALAPPDATA")} {
				for _, name := range []string{"main.log", "mcp.log", "mcp-server-probe-stdio.log", "claude.log", "window.log"} {
					path := filepath.Join(root, "Claude", "logs", name)
					if b, e := os.ReadFile(path); e == nil {
						low := strings.ToLower(string(b))
						t.Log("application log found:", name)
						if name == "main.log" && strings.Contains(low, "logged out") {
							loggedOut = true
						}
						for _, marker := range []string{"probe-stdio", "mcp", "logged out", "login", "config"} {
							if strings.Contains(low, marker) {
								t.Log("application log signal:", marker)
							}
						}
					}
				}
			}
		} else {
			err = runOwned(child)
		}
		output = logs.String()
	}
	if id == "vscode" {
		// The signed-out Copilot CLI reports some unrelated built-ins as
		// disabled. Inspect the generated user entries by their exact IDs.
		for _, transport := range a.Transports {
			single, e := resolve(exe, "mcp", "get", "probe-"+transport)
			check(t, e)
			child := single.process(ctx, vars)
			child.Dir = dir
			var buf bytes.Buffer
			child.Stdout = &buf
			check(t, runOwned(child))
			content := strings.ToLower(buf.String())
			want := transport
			if transport == "stdio" {
				want = "local"
			}
			if !strings.Contains(content, "status: enabled") || !strings.Contains(content, "type: "+want) || !strings.Contains(content, "source: user") {
				t.Fatalf("Copilot CLI did not recognize the enabled %s user entry", transport)
			}
			t.Log("Copilot CLI enabled user configuration", transport)
		}
	}
	// No client output is published. Summaries are derived from fixed tokens.
	low := strings.ToLower(output)
	for _, known := range []string{"untrusted", "not checked", "not trusted", "sign in", "no mcp servers", "authentication required", "not configured", "failed to connect", "no servers", "not logged in", "unknown command", "invalid configuration", "pending approval", "disconnected", "configuration error", "usage:", "not recognized", "is not a valid", "cannot find module", "invalid type"} {
		if strings.Contains(low, known) {
			t.Log("client status:", known)
		}
	}
	if err != nil {
		t.Errorf("client command failed (%T)", err)
	}
	if id == "vscode-local" {
		b := testRead(t, a.Path)
		obj, e := a.decode(b)
		check(t, e)
		fields, ok := obj[a.Root].(Object)
		if !ok || fields["qa-append"] == nil {
			t.Fatal("VS Code did not update the isolated target")
		}
		output = string(b)
	}
	if signedOutProbe {
		if id != "desktop" || !loggedOut {
			t.Fatal("no signed-out application signal")
		}
		current := testRead(t, a.Path)
		if bytes.Equal(after, current) {
			t.Fatal("no official app configuration rewrite observed")
		}
		doc, err := a.decode(current)
		check(t, err)
		entries, ok := doc[a.Root].(Object)
		if !ok || entries[saved.Key] == nil {
			t.Fatal("test entry missing after rewrite")
		}
		t.Log("Signed-out app started and retained local entry. Authenticated handshake and discovery NOT VERIFIED.")
	}
	recognized := 0
	for _, transport := range a.Transports {
		methods := qaRecorded(filepath.Join(base, transport+".methods"))
		parsed := strings.Contains(output, "probe-"+transport)
		for _, line := range strings.Split(output, "\n") {
			if !strings.Contains(line, "probe-"+transport) {
				continue
			}
			for _, state := range []string{"disconnected", "connected", "disabled", "enabled", "failed", "timeout"} {
				if strings.Contains(strings.ToLower(line), state) {
					t.Logf("%s status: %s", transport, state)
					break
				}
			}
		}
		if id != "vscode-local" && id != "vscode" && !signedOutProbe {
			if !strings.Contains(methods, "initialize") && !strings.Contains(methods, "server/discover") {
				t.Errorf("%s session handshake missing", transport)
			}
			if id != "gemini" && !strings.Contains(methods, "tools/list") {
				t.Errorf("%s tool discovery missing", transport)
			}
		}
		if parsed || methods != "" {
			recognized++
		}
		t.Logf("%s/%s client=%s transport=%s listed=%t methods=%s", runtime.GOOS, runtime.GOARCH, id, transport, parsed, nonempty(methods, "none"))
	}
	backups, e := h.Backups()
	check(t, e)
	if len(backups) != 1 {
		t.Fatal("backup missing")
	}
	live, err := os.ReadFile(a.Path)
	check(t, err)
	if bytes.Equal(after, live) {
		check(t, h.Restore(backups[0].ID, true))
		if before != nil {
			if !bytes.Equal(testRead(t, a.Path), before) {
				t.Fatal("wrong bytes after restore")
			}
		} else if _, e = os.Stat(a.Path); !os.IsNotExist(e) {
			t.Fatal("new file still present")
		}
		t.Log("exact restoration verified")
	} else {
		verifyCode(t, h.Restore(backups[0].ID, true), "drift")
		t.Log("client made its own changes, restore safely blocked")
		review, e := h.Detach(backups[0].ID, "")
		if e != nil && id == "vscode-local" {
			prev, _ := a.decode(after)
			current, _ := a.decode(live)
			was, _ := prev[a.Root].(Object)
			is, _ := current[a.Root].(Object)
			for k, v := range was {
				t.Logf("client preserved entry %s exactly: %v", k, bytes.Equal(encode(v), encode(is[k])))
				entry, _ := is[k].(Object)
				old, _ := v.(Object)
				for _, typ := range []string{"http", "sse", "stdio"} {
					if entry["type"] == typ {
						t.Logf("client wrote %s type=%s URL matches=%v fields=%d", k, typ, old["url"] == entry["url"], len(entry))
					}
				}
			}
		}
		check(t, e)
		if len(review.Keys) != len(a.Transports) {
			t.Fatal("unexpected removal scope")
		}
		_, e = h.Detach(backups[0].ID, review.Token)
		check(t, e)
		kept, e := a.decode(testRead(t, a.Path))
		check(t, e)
		fields, _ := kept[a.Root].(Object)
		for _, k := range review.Keys {
			if _, ok := fields[k]; ok {
				t.Fatal("added entry remains")
			}
		}
		if id == "vscode-local" && fields["qa-append"] == nil {
			t.Fatal("VS Code entry removed")
		}
		reverse, e := h.Backups()
		check(t, e)
		if len(reverse) != 1 || !reverse[0].Removal {
			t.Fatal("missing undo backup")
		}
		check(t, h.Restore(reverse[0].ID, true))
		if !bytes.Equal(live, testRead(t, a.Path)) {
			t.Fatal("client rewrite did not round trip")
		}
		t.Log("selective removal and exact post-client restoration verified")
	}
	if signedOutProbe {
		return
	}
	if recognized != len(a.Transports) {
		t.Fatalf("recognized %d of %d generated entries", recognized, len(a.Transports))
	}
	if id == "codex" && !strings.Contains(output, "text_stats") {
		t.Fatal("Codex did not discover Toolbox")
	}
	if id == "desktop" && !strings.Contains(qaRecorded(filepath.Join(base, "stdio.methods")), "initialize") && !strings.Contains(qaRecorded(filepath.Join(base, "stdio.methods")), "server/discover") {
		t.Fatal("Desktop did not establish a local session")
	}
}
