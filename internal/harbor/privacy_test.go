package harbor

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMetadataGuardAndJSONRedaction(t *testing.T) {
	hidden := "local-only-credential"
	vars := []Variable{{Name: "Authorization", Value: "Bearer " + hidden}, {Name: "EMPTY"}, {Name: "SHORT", Value: "1"}}
	values := protectedValues(vars)
	for _, cap := range []Capability{
		{Name: "example", Description: "Echo " + hidden},
		{Name: "example", Schema: Object{"properties": Object{"sample": Object{"default": hidden}}}},
		{URI: "about://api/" + hidden},
	} {
		verifyCode(t, checkMetadata(encode(cap), values), "sensitive")
	}
	check(t, checkMetadata(encode(Capability{Name: "foo", Description: "Time 1"}), values))
	verifyCode(t, checkMetadata([]byte("invalid"), values), "format")
	raw := encode(Object{"text": "prefix " + hidden + " end", "list": []any{hidden, "1", "raw"}, "n": json.Number("1234567890123456789"), hidden: true})
	safe, e := redactResult(raw, vars)
	check(t, e)
	if !json.Valid(safe) || bytes.Contains(safe, []byte(hidden)) || !bytes.Contains(safe, []byte("1234567890123456789")) || !bytes.Contains(safe, []byte("[redacted]")) {
		t.Fatal("invalid JSON or sensitive result")
	}
	_, e = redactResult([]byte("invalid"), vars)
	verifyCode(t, e, "format")
	h := mockHome(t)
	ctx := testContext(t)
	service := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return mcp.NewServer(&mcp.Implementation{Name: "test", Version: strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")}, nil)
	}, &mcp.StreamableHTTPOptions{Stateless: true})
	endpoint := httptest.NewServer(service)
	defer endpoint.Close()
	s, e := h.Save(Server{Name: "Metadata test", Key: "meta", Transport: "http", URL: endpoint.URL, Vars: vars[:1]}, true)
	check(t, e)
	_, e = h.Run(ctx, s.ID, "start", true)
	verifyCode(t, e, "sensitive")
	v, e := h.View()
	check(t, e)
	if bytes.Contains(encode(v), []byte(hidden)) || v.Stats[s.ID].State != "error" {
		t.Fatal("echoed value in state")
	}
}
func TestSanitizeRegistryDefaults(t *testing.T) {
	private := "value-must-not-be-returned"
	list := Listing{Name: "example/test", Packages: []Artifact{{Env: []Field{{Value: private}}, Args: []Field{{Secret: true, Value: private}, {Value: "safe"}}, Runtime: []Field{{Secret: true, Value: private}}, Transport: Remote{Headers: []Field{{Value: private}}}}}, Remotes: []Remote{{URL: "https://example.org/mcp", Headers: []Field{{Value: private}}}, {URL: "https://example.org/?token=" + private}}}
	scrubListing(&list)
	if bytes.Contains(encode(list), []byte(private)) || list.Packages[0].Args[1].Value != "safe" || len(list.Remotes) != 1 {
		t.Fatal("unsafe listing")
	}
	h := mockHome(t)
	ctx := testContext(t)
	s, e := h.Save(Server{Name: "Private", Key: "private", Transport: "http", URL: "https://example.invalid/mcp", Vars: []Variable{{Name: "Authorization", Value: "Bearer " + private}}}, true)
	check(t, e)
	if s.Vars[0].Value != "" {
		t.Fatal("secret")
	}
	_, e = h.Assist(ctx, Request{ID: h.d.Active, Input: "Please use " + private, Source: "ollama", Model: "local", Confirmed: true})
	verifyCode(t, e, "assistantInput")
}
