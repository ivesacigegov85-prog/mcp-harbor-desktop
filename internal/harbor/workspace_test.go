package harbor

import (
	"bytes"
	"net/http"
	"slices"
	"testing"
)

func TestQuickFindReflectsConnectedToolsOnly(t *testing.T) {
	h := mockHome(t)
	ctx := testContext(t)
	id := h.d.active().Servers[0].ID
	query := func() []ToolLabel {
		reply := h.Dispatch(ctx, "toolIndex", string(encode(Request{ID: h.d.Active})))
		if reply.Error != "" {
			t.Fatal(reply.Error)
		}
		return reply.Value.([]ToolLabel)
	}
	if len(query()) != 0 {
		t.Fatal("reported tools on stopped server")
	}
	_, e := h.toolIndex(h.d.Profiles[1].ID)
	verifyCode(t, e, "drift")
	_, e = h.Run(ctx, id, "start", true)
	check(t, e)
	before, e := h.v.events(100)
	check(t, e)
	tools := query()
	if len(tools) != 4 || !slices.Contains(tools, ToolLabel{id, "text_stats"}) || bytes.Contains(encode(tools), []byte("description")) {
		t.Fatal("unexpected tool index", tools)
	}
	after, e := h.v.events(100)
	check(t, e)
	if !slices.Equal(before, after) {
		t.Fatal("quick search performed an action")
	}
	_, e = h.Run(ctx, id, "stop", true)
	check(t, e)
	if len(query()) != 0 {
		t.Fatal("stale tool after stop")
	}
}

func TestDesktopCommandValidation(t *testing.T) {
	h := mockHome(t)
	ctx := testContext(t)
	profile := h.d.Active
	id := h.d.active().Servers[0].ID
	original := h.d.active().Servers[0]
	take := func(action string, r Request, reason string) any {
		t.Helper()
		reply := h.Dispatch(ctx, action, string(encode(r)))
		if reply.Error != reason {
			t.Fatalf("%s: expected %s got %s", action, reason, reply.Error)
		}
		return reply.Value
	}
	routes(t, func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "registry.modelcontextprotocol.io" {
			return respond(200, `{"servers":[],"metadata":{}}`)
		}
		if r.URL.Host == "api.github.com" {
			return respond(200, `{"stargazers_count":2,"license":{"spdx_id":"MIT"}}`)
		}
		t.Fatal("unexpected request")
		return nil, nil
	})
	take("install", Request{}, "confirm")
	take("install", Request{Confirmed: true}, "drift")
	take("remove", Request{ID: id}, "confirm")
	take("rollback", Request{ID: id}, "confirm")
	take("restore", Request{ID: id}, "confirm")
	take("restore", Request{ID: id, Confirmed: true}, "noBackup")
	take("restoreSnapshot", Request{ID: id, Confirmed: true}, "drift")
	take("metadata", Request{}, "package")
	take("prepare", Request{}, "package")
	take("import", Request{Input: "{"}, "format")
	take("sync", Request{}, "invalid")
	take("toolIndex", Request{ID: "other"}, "drift")
	take("catalog", Request{ID: profile}, "")
	take("clearCatalog", Request{ID: profile}, "confirm")
	take("bookmark", Request{ID: profile, Source: "official", Name: "org.example/test"}, "")
	take("unbookmark", Request{ID: profile, Source: "official", Name: "org.example/test"}, "")
	take("search", Request{Source: "official", Input: "public"}, "")
	repo := take("repository", Request{Input: "https://github.com/example/public"}, "").(Object)
	if repo["license"] != "MIT" {
		t.Fatal("missing license")
	}
	take("search", Request{Input: "password=example"}, "invalid")
	take("clearCatalog", Request{ID: profile, Confirmed: true}, "")
	patch := testLocal()
	patch.Command = ""
	patch.Package = &Package{Kind: "npm", Name: "harbor-extension-local", Version: "1.2.3"}
	patch.Key = original.Key
	take("prepare", Request{Server: patch}, "conflict")
	patch.ID = id
	take("prepare", Request{Server: patch}, "unknown")
	patch.ID = ""
	patch.Key = "local"
	patch.Package.Version = "not pinned"
	take("prepare", Request{Server: patch}, "package")
	if len(h.installs) != 0 || len(h.running) != 0 {
		t.Fatal("validation created a launch or installation")
	}
}
