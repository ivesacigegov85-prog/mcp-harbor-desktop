package harbor

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEncryptedCatalog(t *testing.T) {
	dir := t.TempDir()
	keys := testStore{}
	h, e := newHub(dir, keys, nil)
	check(t, e)
	s := testLocal()
	s.Vars = []Variable{{Name: "MY_KEY", Value: "meaningful-value-never-exposed", Required: true}}
	saved, e := h.Save(s, true)
	check(t, e)
	if !saved.Vars[0].Set || saved.Vars[0].Value != "" {
		t.Fatal("value leaked")
	}
	saved.Favorite = true
	_, e = h.Save(saved, false)
	check(t, e)
	if h.d.active().server(saved.ID).Vars[0].Value != s.Vars[0].Value {
		t.Fatal("value not kept")
	}
	view, e := h.View()
	check(t, e)
	b, e := h.Export()
	check(t, e)
	secret := []byte(s.Vars[0].Value)
	for _, v := range [][]byte{b, encode(view), testRead(t, filepath.Join(dir, "harbor.db"))} {
		if bytes.Contains(v, secret) {
			t.Error("exposed variable")
		}
	}
	h.Close()
	reopened, e := newHub(dir, keys, nil)
	check(t, e)
	if reopened.d.active().server(saved.ID).Vars[0].Value == "" {
		t.Fatal("missing secure state")
	}
	reopened.Close()
	_, e = newHub(dir, testStore{}, nil)
	verifyCode(t, e, "locked")
	for k := range keys {
		keys[k] = "invalid!"
	}
	_, e = newHub(dir, keys, nil)
	verifyCode(t, e, "locked")
}
func TestLifecycleAndRollback(t *testing.T) {
	h := mockHome(t)
	ctx := testContext(t)
	s := testLocal()
	s.Command, _ = os.Executable()
	s.Args = []string{"--builtin", "toolbox"}
	_, e := h.Save(s, false)
	verifyCode(t, e, "confirm")
	saved, e := h.Save(s, true)
	check(t, e)
	_, e = h.Save(s, true)
	verifyCode(t, e, "conflict")
	id := saved.ID
	_, e = h.Run(ctx, id, "start", false)
	verifyCode(t, e, "confirm")
	_, e = h.Run(ctx, id, "start", true)
	check(t, e)
	_, e = h.Run(ctx, id, "start", true)
	check(t, e)
	info, e := h.Inspect(id)
	check(t, e)
	if len(info.Tools) == 0 {
		t.Fatal()
	}
	v, e := h.View()
	check(t, e)
	if v.Stats[id].PID == 0 || v.Stats[id].State != "running" || v.Stats[id].RSS == nil {
		t.Fatal("missing telemetry")
	}
	_, e = h.Call(ctx, Call{ID: id, Kind: "tool", Name: "text_stats", Input: `{"text":"sensitive-input"}`, Confirmed: true})
	check(t, e)
	_, e = h.Call(ctx, Call{ID: id, Kind: "tool", Name: "text_stats", Input: "{}", Confirmed: true})
	verifyCode(t, e, "arguments")
	_, e = h.Run(ctx, id, "restart", true)
	check(t, e)
	_, e = h.Run(ctx, id, "stop", true)
	check(t, e)
	saved.Command = "harbor-missing-binary"
	_, e = h.Save(saved, true)
	check(t, e)
	_, e = h.Run(ctx, id, "check", true)
	verifyCode(t, e, "dependency")
	v, e = h.View()
	check(t, e)
	if v.Stats[id].Previous == 0 || v.Stats[id].Errors == 0 {
		t.Fatal("no state after failure")
	}
	verifyCode(t, h.Rollback(id, false), "confirm")
	check(t, h.Rollback(id, true))
	_, e = h.Run(ctx, id, "check", true)
	check(t, e)
	v, e = h.View()
	check(t, e)
	if v.Stats[id].State != "stopped" {
		t.Fatal("one-time probe leaked")
	}
	if strings.Contains(string(encode(v.Events)), "sensitive-input") {
		t.Fatal("history leaked input")
	}
	verifyCode(t, h.Remove(id, false), "confirm")
	check(t, h.Remove(id, true))
	_, e = h.Run(ctx, id, "start", true)
	verifyCode(t, e, "unknown")
}
func TestProfilesAndMigration(t *testing.T) {
	h := mockHome(t)
	id := h.d.Active
	check(t, h.Snapshot("Before"))
	s := testRemote()
	s.Vars = []Variable{{Name: "Authorization", Value: "never-export-me", Required: true}}
	saved, e := h.Save(s, true)
	check(t, e)
	sid := h.d.Snapshots[0].ID
	changes, e := h.RestoreSnapshot(sid, false)
	check(t, e)
	if len(changes) != 1 || changes[0].Before.Key != s.Key || strings.Contains(string(encode(changes)), s.Vars[0].Value) {
		t.Fatal("diff")
	}
	data, e := h.Export()
	check(t, e)
	f, e := h.Import(data, false)
	check(t, e)
	if h.d.Active != id || len(f.Servers) != 2 {
		t.Fatal()
	}
	_, e = h.Import(data, true)
	check(t, e)
	imp := h.d.active().Servers[1]
	if imp.ID == saved.ID || len(imp.missing()) != 1 || !imp.Review {
		t.Fatal("unsafe migration")
	}
	_, e = h.Run(t.Context(), imp.ID, "start", false)
	verifyCode(t, e, "review")
	_, e = h.Run(t.Context(), imp.ID, "start", true)
	verifyCode(t, e, "missing")
	check(t, h.Profile(id, ""))
	_, e = h.RestoreSnapshot(sid, true)
	check(t, e)
	if len(h.d.active().Servers) != 1 {
		t.Fatal()
	}
	check(t, h.Profile("", "Research"))
	verifyCode(t, h.Profile("", "Research"), "conflict")
	verifyCode(t, h.Profile("abc", ""), "unknown")
	f.Servers[1].Vars[0].Value = "forbidden"
	_, e = readMigration(encode(f))
	verifyCode(t, e, "sensitive")
	_, e = readMigration(append(data, []byte("{}")...))
	verifyCode(t, e, "format")
	_, e = readMigration([]byte(`{"format":"mcp-harbor/1","name":"a","injected":true}`))
	verifyCode(t, e, "format")
	verifyCode(t, h.ChangePrefs(Preferences{"cn", "blue", true}), "invalid")
	check(t, h.ChangePrefs(Preferences{"en", "dark", true}))
	if !h.English() || !h.UseTray() {
		t.Fatal()
	}
}
func TestPolicy(t *testing.T) {
	for _, v := range []string{"http://example.com/mcp", "https://u:p@example.org", "https://example.org/m?key=123", "https://example.org/token/value", "file:///etc", "http://127.0.0.1:444/#private"} {
		if validEndpoint(v) {
			t.Errorf("accepted %s", v)
		}
	}
	if !validEndpoint("http://localhost:8845/mcp") || !validEndpoint("https://example.org/mcp") {
		t.Fatal("URL")
	}
	s := testLocal()
	s.ID = newID()
	s.Args = []string{"--api-key", "not-a-key"}
	verifyCode(t, validate(s), "sensitive")
	s.Args = nil
	s.Vars = []Variable{{Name: "A"}, {Name: "a"}}
	verifyCode(t, validate(s), "variable")
	s.Vars = []Variable{{Name: "A", Value: "bad\nvalue"}}
	verifyCode(t, validate(s), "variable")
	s = testRemote()
	s.ID = newID()
	s.Vars = []Variable{{Name: "Host"}}
	verifyCode(t, validate(s), "variable")
	for _, code := range []string{"timeout", "auth", "tls", "endpoint", "network", "exited", "protocol"} {
		msgs := map[string]string{"auth": "403", "endpoint": "404", "network": "connect error", "exited": "EOF"}
		verifyCode(t, protocolError(fail(nonempty(msgs[code], code))), code)
	}
	t.Setenv("HARBOR_PRIVATE_TEST", "forbidden")
	if strings.Contains(strings.Join(environment(nil), ","), "forbidden") {
		t.Fatal("inherited ambient variables")
	}
	if !strings.Contains(strings.Join(environment([]Variable{{Name: "X_TEST", Value: "safe"}}), ","), "X_TEST=safe") {
		t.Fatal()
	}
}
func TestDispatchAndDoctor(t *testing.T) {
	h := mockHome(t)
	id := h.d.active().Servers[0].ID
	query := func(action string, r Request) any {
		t.Helper()
		answer := h.Dispatch(t.Context(), action, string(encode(r)))
		if answer.Error != "" {
			t.Fatalf("%s: %s", action, answer.Error)
		}
		return answer.Value
	}
	if h.Dispatch(t.Context(), "view", "invalid").Error != "invalid" || h.Dispatch(t.Context(), "unknown", "{}").Error != "unknown" {
		t.Fatal()
	}
	for _, action := range []string{"view", "clients", "events", "sources", "backups", "updates", "export"} {
		query(action, Request{})
	}
	query("builtin", Request{Name: "clock"})
	query("snapshot", Request{Name: "Settings"})
	query("preferences", Request{Prefs: Preferences{"zh", "light", false}})
	saved := query("save", Request{Server: testRemote(), Confirmed: true}).(Server)
	query("remove", Request{ID: saved.ID, Confirmed: true})
	query("start", Request{ID: id})
	query("inspect", Request{ID: id})
	query("call", Request{Call: Call{ID: id, Kind: "tool", Name: "current_time", Input: "{}", Confirmed: true}})
	r := query("doctor", Request{Confirmed: true}).(Report)
	if len(r.Results) != 2 || r.Results[0].Problem != "" {
		t.Fatal(r.Results)
	}
	query("stop", Request{ID: id})
	query("profile", Request{Name: "Office"})
	if h.Dispatch(context.Background(), "doctor", "{}").Error != "confirm" {
		t.Fatal()
	}
	if !json.Valid(encode(r)) {
		t.Fatal("invalid report")
	}
}
