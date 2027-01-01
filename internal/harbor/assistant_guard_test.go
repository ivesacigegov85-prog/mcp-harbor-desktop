package harbor

import (
	"context"
	"slices"
	"testing"
)

func TestAssistantConfirmationLanguage(t *testing.T) {
	h := mockHome(t)
	id := h.d.active().Servers[0].ID
	for _, tc := range []struct{ input, intent, reason string }{
		{"不要启动 Harbor Toolbox", "help", "negative"},
		{"请勿重启 Harbor Toolbox", "help", "negative"},
		{"先不要关闭服务", "help", "negative"},
		{"Don’t launch Harbor Toolbox", "help", "negative"},
		{"Never restart it", "help", "negative"},
		{"If it fails, stop Harbor Toolbox", "help", "multiple"},
		{"先启动 Harbor Toolbox，然后停止它", "help", "multiple"},
		{"Stop and restart Harbor Toolbox", "help", "multiple"},
		{"Start Harbor Toolbox and delete everything", "help", "unsupported"},
		{"卸载并更新服务", "help", "unsupported"},
		{"打开离线目录", "offline", ""},
		{"Browse offline", "offline", ""},
		{"有哪些无需安装的工具", "builtin", ""},
		{"Show built-in tools", "builtin", ""},
		{"统计字数：不要启动或停止它", "stats", ""},
		{"Count words: stop then start", "stats", ""},
		{"重新启动 Harbor Toolbox", "restart", ""},
		{"Which servers are stopped?", "status", ""},
		{"现在首尔几点", "time", ""},
		{"What time is it in Toronto?", "time", ""},
	} {
		g, e := h.Assist(t.Context(), Request{Source: "offline", ID: h.d.Active, Target: id, Input: tc.input})
		if e != nil || g.Intent != tc.intent || g.Reason != tc.reason {
			t.Errorf("%q: got %+v %v", tc.input, g, e)
		}
		if tc.reason != "" && (g.Tool != "" || len(g.IDs)+len(g.Clients) != 0) {
			t.Fatal("ambiguous instruction kept executable details")
		}
	}
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{"Sync Harbor Toolbox to VS Code and Cursor", []string{"cursor", "vscode"}},
		{"同步到 Visual Studio Code", []string{"vscode"}},
		{"同步到 VS Code 本地", []string{"vscode-local"}},
		{"Sync to VSCode Local", []string{"vscode-local"}},
		{"同步到 Codex、Claude Code 和 Gemini", []string{"claude", "codex", "gemini"}},
	} {
		g, e := h.Assist(t.Context(), Request{Source: "offline", ID: h.d.Active, Input: tc.input})
		if e != nil || g.Intent != "sync" || !slices.Equal(g.Clients, tc.want) {
			t.Fatal(tc, g, e)
		}
	}
	for _, tc := range []struct{ input, target string }{
		{"restart item", ""}, {"stop italic", ""}, {"start AnotherToolbox", "toolbox"}, {"stop it", "other"},
	} {
		if len(matchTargets(h.d.active().Servers, tc.input, tc.target, id)) != 0 {
			t.Fatal("unintended target", tc)
		}
	}
	for _, intent := range []string{"doctor", "sync", "start", "stop", "restart", "rollback", "updates", "check"} {
		g, e := resolveSuggestion(Suggestion{Intent: intent, Target: "toolbox"}, "show status", "", h.d.active().Servers)
		if e != nil || g.Reason != "unclear" || g.Intent != "help" {
			t.Fatal("provider override", g, e)
		}
	}
	if len(h.running) > 0 {
		t.Fatal("command planned with side effects")
	}
}

func TestLocalPrivacyAcrossProfiles(t *testing.T) {
	h := mockHome(t)
	ctx := testContext(t)
	h.sources["official"] = testCatalog(func(context.Context, string, string) (Page, error) {
		t.Fatal("private value reached network")
		return Page{}, nil
	})
	current := h.d.Active
	other := h.d.Profiles[1].ID
	key := "other-key-" + newID()
	h.d.AssistantKeys = map[string]string{other: key}
	server := func(value string) Server {
		return Server{Vars: []Variable{{Name: "Authorization", Value: "Bearer " + value}}}
	}
	old, previous, personal := newID(), newID(), newID()
	h.d.Profiles[1].Servers = []Server{server(personal)}
	h.d.Snapshots = []Snapshot{{ProfileID: current, Servers: []Server{server(old)}}}
	h.d.Verified[newID()] = []Good{{Server: server(previous)}}
	for _, token := range []string{key, old, previous, personal} {
		q := "find " + token
		_, e := h.Search(ctx, "official", q, "", false)
		verifyCode(t, e, "sensitive")
		_, e = h.Search(ctx, "official", "test", token, false)
		verifyCode(t, e, "sensitive")
		verifyCode(t, h.savedSearch(current, q, true), "sensitive")
		for _, m := range []string{"offline", "openai", "ollama"} {
			_, e = h.Assist(ctx, Request{ID: current, Source: m, Input: q, Confirmed: true})
			verifyCode(t, e, "assistantInput")
		}
	}
}
