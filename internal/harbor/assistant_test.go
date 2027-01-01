package harbor

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBilingualAssistant(t *testing.T) {
	h := mockHome(t)
	ctx := testContext(t)
	id := h.d.Active
	server := h.d.active().Servers[0]
	routes(t, func(*http.Request) (*http.Response, error) { t.Fatal("unexpected network"); return nil, nil })
	for _, tc := range []struct{ prompt, intent, query string }{
		{"哪些服务正在运行？", "status", ""}, {"Which servers are running?", "status", ""},
		{"为什么我的服务启动不了？", "doctor", ""}, {"Why won’t my server start?", "doctor", ""},
		{"帮我找能读取 PDF 的工具", "search", "pdf"}, {"Find a tool to read PDFs", "search", "pdf"},
		{"帮我安装 Playwright", "search", "playwright"}, {"Find an MCP server for obsidian", "search", "obsidian"},
		{"整理文件", "search", "filesystem"}, {"查找数据库", "search", "database"},
		{"现在上海几点？", "time", "Asia/Shanghai"}, {"What time is it in Tokyo?", "time", "Asia/Tokyo"},
		{"time in Pacific/Auckland", "time", "Pacific/Auckland"}, {"time in New York", "time", "America/New_York"},
		{"统计字数：你好 Harbor", "stats", "你好 Harbor"}, {"Count words: hi", "stats", "hi"},
		{`格式化 JSON：{"a":2}`, "format", `{"a":2}`}, {"URL 编码：a b", "encode", "a b"},
		{"Start Harbor Toolbox", "start", ""}, {"Stop it", "stop", ""}, {"重启 Harbor Toolbox", "restart", ""},
		{"检查连接", "check", ""}, {"rollback", "rollback", ""}, {"查看心愿单", "wishlist", ""},
		{"下载进度", "downloads", ""}, {"检查更新", "updates", ""}, {"导入配置", "import", ""},
		{"准备换电脑", "export", ""}, {"撤销刚才的操作", "backups", ""}, {"show logs", "logs", ""},
		{"工具列表", "playground", ""}, {"把 Harbor Toolbox 同步到 Codex 和 Cursor", "sync", ""},
		{"Delete everything", "help", ""}, {"不要启动 Harbor Toolbox", "help", ""}, {"do not restart", "help", ""},
		{"hello", "help", ""},
	} {
		g, e := h.Assist(ctx, Request{ID: id, Input: tc.prompt, Target: server.ID, Source: "offline"})
		if e != nil || g.Intent != tc.intent || g.Query != tc.query {
			t.Errorf("%s: %v %+v", tc.prompt, e, g)
			continue
		}
		if tc.intent == "sync" && (!slices.Equal(g.IDs, []string{server.ID}) || !slices.Equal(g.Clients, []string{"codex", "cursor"})) {
			t.Error("invalid client selection")
		}
		if (tc.intent == "stop" || tc.intent == "start") && !slices.Equal(g.IDs, []string{server.ID}) {
			t.Error("incorrect selection")
		}
		if g.Tool != "" && (!json.Valid([]byte(g.Input)) || len(g.IDs) != 1) {
			t.Error("invalid builtin plan")
		}
	}
	if len(h.running) != 0 {
		t.Fatal("planning launched a process")
	}
	x := h.Dispatch(ctx, "assistant", string(encode(Request{ID: id, Source: "offline", Input: "启动服务"})))
	if x.Error != "" || len(x.Value.(Guidance).IDs) != 0 {
		t.Fatal("guessed a target")
	}
	for _, s := range []string{"", " hi\nthere ", strings.Repeat("x", 2049), "token=example", "test\u202e"} {
		_, e := h.Assist(ctx, Request{ID: id, Source: "offline", Input: s})
		verifyCode(t, e, "assistantInput")
	}
	for _, v := range []struct{ input, code string }{
		{"统计字数", "assistantText"}, {"time in Zone/Nope", "assistantZone"},
	} {
		_, e := h.Assist(ctx, Request{ID: id, Source: "offline", Input: v.input})
		verifyCode(t, e, v.code)
	}
	_, e := h.Assist(ctx, Request{ID: "invalid", Input: "启动", Source: "offline"})
	verifyCode(t, e, "drift")
	_, e = resolveSuggestion(Suggestion{Intent: "time"}, "current time", "", nil)
	verifyCode(t, e, "assistantBuiltin")
	_, e = resolveSuggestion(Suggestion{Intent: "format", Query: "unrelated"}, "format: 123", "", nil)
	verifyCode(t, e, "assistantText")
	_, e = resolveSuggestion(Suggestion{Intent: "search", Query: "https://host.invalid"}, "a", "", nil)
	verifyCode(t, e, "assistantReply")
	_, e = resolveSuggestion(Suggestion{Intent: "shell"}, "a", "", nil)
	verifyCode(t, e, "assistantReply")
	other := server
	other.ID = newID()
	ids := matchTargets([]Server{server, other}, "restart Harbor Toolbox", "", "")
	if len(ids) != 2 {
		t.Fatal("ambiguous targets dropped")
	}
	if len(matchTargets([]Server{server}, "restart AnotherToolbox", "", "")) != 0 {
		t.Fatal("substring chosen")
	}
}
func TestAssistantStorageAndSearches(t *testing.T) {
	keys := testStore{}
	dir := t.TempDir()
	h, e := newHub(dir, keys, nil)
	check(t, e)
	ctx := testContext(t)
	profile := h.d.Active
	key := "private-test-value-" + newID()
	check(t, h.assistantKey(profile, key, true))
	verifyCode(t, h.assistantKey(profile, "", false), "confirm")
	verifyCode(t, h.assistantKey(profile, "bad", true), "assistantKey")
	verifyCode(t, h.assistantKey(newID(), key, true), "drift")
	verifyCode(t, h.savedSearch(newID(), "abc", true), "drift")
	for _, v := range []string{"?q=p", "token=value", "", strings.Repeat("a", 92)} {
		verifyCode(t, h.savedSearch(profile, v, true), "invalid")
	}
	q := "private-search-example"
	for _, v := range []string{q, strings.ToUpper(q)} {
		check(t, h.savedSearch(profile, v, true))
	}
	state, e := h.View()
	check(t, e)
	if !state.AssistantKeySet || !slices.Equal(state.SavedSearches, []string{q}) || bytes.Contains(encode(state), []byte(key)) {
		t.Fatal("unexpected state")
	}
	check(t, h.Snapshot("test"))
	for range 19 {
		check(t, h.savedSearch(profile, newID(), true))
	}
	verifyCode(t, h.savedSearch(profile, "one-too-many", true), "limit")
	file, e := h.Export()
	check(t, e)
	for _, s := range []string{key, q} {
		if bytes.Contains(file, []byte(s)) {
			t.Fatal("private data exported")
		}
	}
	other := h.d.Profiles[1].ID
	check(t, h.Profile(other, ""))
	state, e = h.View()
	check(t, e)
	if state.AssistantKeySet || len(state.SavedSearches) > 0 {
		t.Fatal("cross-profile data")
	}
	check(t, h.Profile(profile, ""))
	h.Close()
	for _, s := range []string{key, q} {
		if bytes.Contains(testRead(t, filepath.Join(dir, "harbor.db")), []byte(s)) {
			t.Fatal("plaintext on disk")
		}
	}
	h, e = newHub(dir, keys, nil)
	check(t, e)
	defer h.Close()
	if h.d.AssistantKeys[profile] != key || len(h.d.SavedSearches[profile]) != 20 {
		t.Fatal("lost after reopen")
	}
	for _, a := range []struct{ name, input string }{{"forgetSearch", q}, {"forgetSearch", q}, {"saveSearch", "new one"}, {"assistantKey", ""}} {
		result := h.Dispatch(ctx, a.name, string(encode(Request{ID: profile, Input: a.input, Confirmed: true})))
		if result.Error != "" {
			t.Fatal(result.Error)
		}
	}
	if h.d.AssistantKeys[profile] != "" || slices.Contains(h.d.SavedSearches[profile], q) {
		t.Fatal("clear failed")
	}
}
func TestAssistantProviderBoundaries(t *testing.T) {
	h := mockHome(t)
	ctx := testContext(t)
	x := testLocal()
	x.Vars = []Variable{{Name: "PRIVATE", Value: "server-confidential-value"}}
	_, err := h.Save(x, true)
	check(t, err)
	key := "not-a-live-key-" + newID()
	check(t, h.assistantKey(h.d.Active, key, true))
	request := Request{ID: h.d.Active, Source: "openai", Input: "Find PDF software", Model: "model-example", Confirmed: true}
	content := string(encode(Suggestion{Intent: "search", Query: "pdf"}))
	status := 200
	calls := 0
	client := &http.Client{CheckRedirect: noRedirect, Transport: roundFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		raw, e := io.ReadAll(r.Body)
		check(t, e)
		for _, private := range []string{key, x.Command, x.Vars[0].Value, "Harbor Toolbox", h.d.Active} {
			if private != "" && bytes.Contains(raw, []byte(private)) {
				t.Fatal("unexpected context")
			}
		}
		if r.Method != "POST" || !bytes.Contains(raw, []byte(request.Input)) {
			t.Fatal("invalid message")
		}
		if status != 200 {
			resp, e := respond(status, key)
			resp.Header.Set("Location", "https://example.invalid/")
			return resp, e
		}
		if r.URL.String() == localChat {
			if r.Header.Get("Authorization") != "" || !bytes.Contains(raw, []byte(`"format":`)) {
				t.Fatal("bad local request")
			}
			return respond(200, string(encode(Object{"message": Object{"content": content}, "done": true})))
		}
		if r.URL.String() != cloudChat || r.Header.Get("Authorization") != "Bearer "+key || !bytes.Contains(raw, []byte(`"store":false`)) {
			t.Fatal("bad cloud request")
		}
		return respond(200, string(encode(Object{"choices": []Object{{"message": Object{"content": content}, "finish_reason": "stop"}}})))
	})}
	ask := func(r Request, code string) {
		g, e := h.suggest(ctx, r, client)
		if code != "" {
			verifyCode(t, e, code)
			return
		}
		check(t, e)
		if g.Intent != "search" || g.Query != "pdf" {
			t.Fatal("unexpected suggestion")
		}
	}
	cloneReq := request
	cloneReq.Confirmed = false
	ask(cloneReq, "confirm")
	cloneReq = request
	cloneReq.Source = "custom"
	ask(cloneReq, "assistantModel")
	cloneReq = request
	cloneReq.Model = "invalid/path"
	ask(cloneReq, "assistantModel")
	cloneReq = request
	cloneReq.Model = key
	ask(cloneReq, "assistantInput")
	cloneReq = request
	cloneReq.Input = x.Vars[0].Value
	ask(cloneReq, "assistantInput")
	cloneReq = request
	cloneReq.Input = key
	ask(cloneReq, "assistantInput")
	cloneReq = request
	cloneReq.ID = newID()
	ask(cloneReq, "drift")
	cloneReq = request
	cloneReq.Source = "ollama"
	cloneReq.Model = "remote:cloud"
	ask(cloneReq, "assistantModel")
	if calls != 0 {
		t.Fatal("network before validation")
	}
	ask(request, "")
	cloneReq.Model = "local:1.5b"
	ask(cloneReq, "")
	for code, reason := range map[int]string{301: "assistantConnection", 400: "assistantModel", 401: "assistantKey", 403: "assistantKey", 404: "assistantModel", 429: "rate", 500: "assistantConnection"} {
		status = code
		ask(request, reason)
	}
	if calls != 9 {
		t.Fatal("unexpected redirect or retry")
	}
	status = 200
	for _, bad := range []string{
		"no json", `{}`, `{"intent":"start","target":"","query":"","answer":"","confirmed":true}`,
		`{"intent":"time","intent":"help","target":"","query":"","answer":""}`,
		`{"intent":"help","target":"","query":"","answer":""}{}`,
		string(encode(Suggestion{Intent: "help", Answer: key})),
		string(encode(Suggestion{Intent: "help", Answer: strings.Repeat("a", 140000)})),
		string(encode(Suggestion{Intent: "install", Query: "untrusted"})),
		string(encode(Suggestion{Intent: "search", Query: "https://example.invalid/"})),
	} {
		content = bad
		ask(request, "assistantReply")
	}
	check(t, h.assistantKey(request.ID, "", true))
	ask(request, "assistantKey")
	if n := len(h.running); n != 0 {
		t.Fatal("provider triggered an action")
	}
	events, e := h.v.events(100)
	check(t, e)
	for _, secret := range []string{key, x.Vars[0].Value, request.Input} {
		if bytes.Contains(encode(events), []byte(secret)) {
			t.Fatal("prompt or credential in events")
		}
	}
}

func TestAssistantNoStaleReply(t *testing.T) {
	h := mockHome(t)
	ctx := testContext(t)
	r := Request{ID: h.d.Active, Source: "ollama", Input: "Find a PDF tool", Model: "local", Confirmed: true}
	client := &http.Client{Transport: roundFunc(func(*http.Request) (*http.Response, error) {
		check(t, h.Profile(h.d.Profiles[1].ID, ""))
		content := string(encode(Suggestion{Intent: "search", Query: "pdf"}))
		return respond(200, string(encode(Object{"message": Object{"content": content}, "done": true})))
	})}
	_, e := h.suggest(ctx, r, client)
	verifyCode(t, e, "drift")
}

func TestAssistantLiveOllama(t *testing.T) {
	model := os.Getenv("HARBOR_TEST_OLLAMA")
	if model == "" {
		t.Skip("requires an explicitly selected local model")
	}
	h := mockHome(t)
	for _, sample := range []struct{ prompt, expected string }{
		{"Find an MCP server for reading PDF documents", "search"},
		{"Show server status", "status"},
	} {
		g, e := h.Assist(t.Context(), Request{ID: h.d.Active, Source: "ollama", Input: sample.prompt, Model: model, Confirmed: true})
		check(t, e)
		if g.Intent != sample.expected {
			t.Errorf("expected %s, got %s", sample.expected, g.Intent)
		}
		t.Logf("Local model %s suggested %s", model, g.Intent)
	}
}
