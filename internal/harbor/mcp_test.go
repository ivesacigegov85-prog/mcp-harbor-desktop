package harbor

import (
	"context"
	"encoding/json"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == "--qa-toolbox" {
		if tracedToolbox(os.Args[2]).Run(context.Background(), &mcp.StdioTransport{}) != nil {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "--test-idle" {
		if os.Args[2] == "worker" {
			if n, _ := os.Stdin.Read(make([]byte, 1)); n != 1 {
				os.Exit(2)
			}
			sub := exec.Command(os.Args[0], "--test-idle", "descendant")
			sub.Stdout = os.Stdout
			if sub.Run() != nil {
				os.Exit(3)
			}
			os.Exit(0)
		}
		_, _ = os.Stdout.Write([]byte{'R'})
		time.Sleep(15 * time.Second)
		os.Exit(0)
	}
	if len(os.Args) == 3 && os.Args[1] == "--test-binding" {
		if os.Getenv("HARBOR_BIND_TEST") != "ephemeral" {
			os.Exit(1)
		}
		os.Exit(0)
	}
	if len(os.Args) == 3 && os.Args[1] == "--builtin" {
		if RunBuiltIn(os.Args[2]) != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func testContext(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	t.Cleanup(cancel)
	return ctx
}
func TestEndToEnd(t *testing.T) {
	for _, kind := range []string{"stdio", "legacy", "http", "http-session", "sse"} {
		t.Run(kind, func(t *testing.T) {
			ctx := testContext(t)
			s := BuiltIn("toolbox")
			if kind == "legacy" {
				s.Legacy = true
			}
			if strings.HasPrefix(kind, "http") || kind == "sse" {
				f := func(*http.Request) *mcp.Server { return LocalServer("toolbox") }
				var h http.Handler = mcp.NewStreamableHTTPHandler(f, &mcp.StreamableHTTPOptions{Stateless: true})
				if kind == "sse" {
					h = mcp.NewSSEHandler(f, nil)
				}
				if kind == "http-session" {
					h = mcp.NewStreamableHTTPHandler(f, nil)
				}
				host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Header.Get("X-Harbor") != "test-value" {
						http.Error(w, "denied", 401)
						return
					}
					h.ServeHTTP(w, r)
				}))
				defer host.Close()
				s.Builtin = ""
				s.Transport = strings.TrimSuffix(kind, "-session")
				s.URL = host.URL
				s.Vars = []Variable{{Name: "X-Harbor", Value: "test-value", Required: true}}
			}
			peer, e := connect(ctx, s, t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer peer.close()
			info, e := peer.inspect(ctx, true)
			if e != nil {
				t.Fatal(e)
			}
			if len(info.Tools) != 4 || len(info.Resources) != 1 || len(info.Prompts) != 1 || !info.HasTools {
				t.Fatal(info)
			}
			if (kind == "legacy" || kind == "http-session" || kind == "sse") != (info.Protocol < "2026-07-28") {
				t.Errorf("protocol %s", info.Protocol)
			}
			t.Logf("protocol=%s server=%s version=%s tools=%d resources=%d prompts=%d", info.Protocol, info.Name, info.Version, len(info.Tools), len(info.Resources), len(info.Prompts))
			for _, c := range []Call{
				{Kind: "tool", Name: "text_stats", Input: `{"text":"Harbor 海"}`, Confirmed: true},
				{Kind: "tool", Name: "format_json", Input: `{"text":"[1,2]"}`, Confirmed: true},
				{Kind: "tool", Name: "encode_url", Input: `{"text":"Go & MCP"}`, Confirmed: true},
				{Kind: "tool", Name: "current_time", Input: `{"zone":"Asia/Shanghai"}`, Confirmed: true},
				{Kind: "prompt", Name: "explain_result", Input: `{"result":"foo"}`, Confirmed: true},
				{Kind: "resource", Name: "harbor://about", Confirmed: true},
			} {
				result, e := peer.call(ctx, info, c, nil)
				if e != nil || result.Failed || !json.Valid([]byte(result.Body)) {
					t.Fatalf("%s result %s %v", c.Name, result.Body, e)
				}
				if c.Name == "text_stats" && !strings.Contains(result.Body, "characters") {
					t.Fatal("unexpected response")
				}
			}
			for _, tc := range []struct {
				call Call
				want string
			}{
				{Call{}, "confirm"},
				{Call{Kind: "tool", Name: "text_stats", Confirmed: true, Input: `{}`}, "arguments"},
				{Call{Kind: "tool", Name: "text_stats", Confirmed: true, Input: `[`}, "json"},
				{Call{Kind: "tool", Name: "other", Confirmed: true, Input: `{}`}, "unknown"},
				{Call{Kind: "resource", Name: "other", Confirmed: true}, "unknown"},
			} {
				if _, e := peer.call(ctx, info, tc.call, nil); e == nil || e.Error() != tc.want {
					t.Errorf("want %s got %v", tc.want, e)
				}
			}
		})
	}
}
