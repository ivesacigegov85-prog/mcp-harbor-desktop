package harbor

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/shirou/gopsutil/v4/process"
)

type Capability struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	URI         string `json:"uri,omitempty"`
	Schema      any    `json:"schema,omitempty"`
	ReadOnly    bool   `json:"readOnly,omitempty"`
}
type Inspection struct {
	Tools     []Capability `json:"tools"`
	Resources []Capability `json:"resources"`
	Prompts   []Capability `json:"prompts"`
	Protocol  string       `json:"protocol"`
	Version   string       `json:"version"`
	Name      string       `json:"name"`
	HasTools  bool         `json:"hasTools"`
	MS        int64        `json:"ms"`
	Checked   int64        `json:"checked"`
}
type session struct {
	protected []string
	peer      *mcp.ClientSession
	cmd       *exec.Cmd
	proc      *process.Process
	started   int64
	cancel    context.CancelFunc
	done      <-chan struct{}
	info      Inspection
}
type scopedTransport struct {
	origin    *url.URL
	vars      []Variable
	transport http.RoundTripper
}

type managedStdio struct {
	*mcp.CommandTransport
	release func()
}

func (t *managedStdio) Connect(ctx context.Context) (mcp.Connection, error) {
	connection, err := t.CommandTransport.Connect(ctx)
	if err == nil {
		t.release = trackTree(t.Command)
	}
	return connection, err
}

func (t *scopedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Scheme != t.origin.Scheme || !strings.EqualFold(r.URL.Host, t.origin.Host) || r.URL.User != nil {
		return nil, fail("url")
	}
	req := r.Clone(r.Context())
	for _, v := range t.vars {
		if v.Value != "" {
			req.Header.Set(v.Name, v.Value)
		}
	}
	return t.transport.RoundTrip(req)
}
func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
func protocolError(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.ToLower(err.Error())
	switch {
	case errors.Is(err, context.DeadlineExceeded) || strings.Contains(msg, "timeout") || strings.Contains(msg, "deadline"):
		return fail("timeout")
	case strings.Contains(msg, "401") || strings.Contains(msg, "403") || strings.Contains(msg, "unauth"):
		return fail("auth")
	case strings.Contains(msg, "certificate") || strings.Contains(msg, "tls"):
		return fail("tls")
	case strings.Contains(msg, "404") || strings.Contains(msg, "405"):
		return fail("endpoint")
	case strings.Contains(msg, "connect") || strings.Contains(msg, "no such host") || strings.Contains(msg, "refused"):
		return fail("network")
	case strings.Contains(msg, "eof") || strings.Contains(msg, "closed"):
		return fail("exited")
	default:
		return fail("protocol")
	}
}
func connect(ctx context.Context, s Server, dir string) (*session, error) {
	if e := validate(s); e != nil {
		return nil, e
	}
	if s.Review {
		return nil, fail("review")
	}
	if len(s.missing()) > 0 {
		return nil, fail("missing")
	}
	procCtx, cancel := context.WithCancel(context.Background())
	live := &session{protected: protectedValues(s.Vars), started: now(), cancel: cancel, done: procCtx.Done()}
	var transport mcp.Transport
	var opts *mcp.ClientSessionOptions
	if s.Legacy || s.Transport == "sse" {
		opts = &mcp.ClientSessionOptions{ProtocolVersion: "2025-11-25"}
	}
	if s.Transport == "stdio" {
		command, e := commandFor(s, dir)
		if e != nil {
			cancel()
			return nil, e
		}
		live.cmd = command.process(procCtx, s.Vars)
		live.cmd.Dir, e = workDir(dir, s.ID)
		if e != nil {
			cancel()
			return nil, e
		}
		live.cmd.Stderr = io.Discard
		owner := &managedStdio{CommandTransport: &mcp.CommandTransport{Command: live.cmd, TerminateDuration: 800 * time.Millisecond, MaxLineLength: MaxFile}}
		transport = owner
		live.cancel = sync.OnceFunc(func() {
			cancel()
			if owner.release != nil {
				owner.release()
			}
		})
	} else {
		u, _ := url.Parse(s.URL)
		cli := &http.Client{Transport: &scopedTransport{u, s.Vars, http.DefaultTransport}, CheckRedirect: noRedirect}
		if s.Transport == "http" {
			transport = &mcp.StreamableClientTransport{Endpoint: s.URL, HTTPClient: cli, MaxRetries: -1, DisableStandaloneSSE: true, MaxEventSize: MaxFile}
		} else {
			transport = &mcp.SSEClientTransport{Endpoint: s.URL, HTTPClient: cli, MaxEventSize: MaxFile}
		}
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "mcp-harbor-desktop", Version: Version}, &mcp.ClientOptions{Logger: slog.New(slog.DiscardHandler)})
	peer, e := client.Connect(ctx, transport, opts)
	if e != nil {
		live.cancel()
		return nil, protocolError(e)
	}
	live.peer = peer
	if live.cmd != nil && live.cmd.Process != nil {
		live.proc, _ = process.NewProcess(int32(live.cmd.Process.Pid))
		if live.proc != nil {
			_, _ = live.proc.Percent(0)
		}
	}
	info, e := live.inspect(ctx, false)
	if e != nil {
		live.close()
		return nil, e
	}
	live.info = info
	return live, nil
}
func (s *session) close() {
	// Close stdin first, giving cooperative servers time to shut down.
	defer s.cancel()
	done := make(chan struct{})
	go func() { _ = s.peer.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
}
func (s *session) inspect(ctx context.Context, recheck bool) (Inspection, error) {
	start := time.Now()
	info := Inspection{Tools: []Capability{}, Resources: []Capability{}, Prompts: []Capability{}}
	init := s.peer.InitializeResult()
	if init == nil || init.Capabilities == nil {
		return info, fail("protocol")
	}
	if init.ServerInfo != nil {
		info.Name = init.ServerInfo.Name
		info.Version = init.ServerInfo.Version
	}
	info.Protocol = init.ProtocolVersion
	caps := init.Capabilities
	if recheck {
		if info.Protocol >= "2026-07-28" {
			current, e := s.peer.Discover(ctx, nil)
			if e != nil {
				return info, protocolError(e)
			}
			if current == nil {
				return info, fail("protocol")
			}
			if current.Capabilities != nil {
				caps = current.Capabilities
			}
		} else if e := s.peer.Ping(ctx, nil); e != nil {
			return info, protocolError(e)
		}
	}
	if caps.Tools != nil {
		info.HasTools = true
		for tool, e := range s.peer.Tools(ctx, nil) {
			if e != nil {
				return info, protocolError(e)
			}
			if tool == nil || len(info.Tools) >= 1000 {
				return info, fail("limit")
			}
			info.Tools = append(info.Tools, Capability{Name: tool.Name, Description: tool.Description, Schema: tool.InputSchema, ReadOnly: tool.Annotations != nil && tool.Annotations.ReadOnlyHint})
		}
	}
	if caps.Resources != nil {
		for r, e := range s.peer.Resources(ctx, nil) {
			if e != nil {
				return info, protocolError(e)
			}
			if r == nil || len(info.Resources) >= 1000 {
				return info, fail("limit")
			}
			info.Resources = append(info.Resources, Capability{Name: r.Name, URI: r.URI, Description: r.Description})
		}
	}
	if caps.Prompts != nil {
		for p, e := range s.peer.Prompts(ctx, nil) {
			if e != nil {
				return info, protocolError(e)
			}
			if p == nil || len(info.Prompts) >= 1000 {
				return info, fail("limit")
			}
			props := map[string]any{}
			required := []string{}
			for _, a := range p.Arguments {
				if a == nil {
					return info, fail("protocol")
				}
				props[a.Name] = map[string]string{"type": "string", "description": a.Description}
				if a.Required {
					required = append(required, a.Name)
				}
			}
			info.Prompts = append(info.Prompts, Capability{Name: p.Name, Description: p.Description, Schema: map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}})
		}
	}
	wire := encode(info)
	if err := checkMetadata(wire, s.protected); err != nil {
		return Inspection{}, err
	}
	if len(wire) > MaxFile {
		return info, fail("limit")
	}
	info.Checked = now()
	info.MS = time.Since(start).Milliseconds()
	return info, nil
}

type Call struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Input     string `json:"input"`
	Confirmed bool   `json:"confirmed"`
}
type Result struct {
	Body   string `json:"body"`
	MS     int64  `json:"ms"`
	Failed bool   `json:"failed"`
}

func validateInput(schema any, input string) (map[string]any, error) {
	if len(input) > 1<<20 {
		return nil, fail("limit")
	}
	var obj map[string]any
	if json.Unmarshal([]byte(input), &obj) != nil || obj == nil {
		return nil, fail("json")
	}
	var model jsonschema.Schema
	if schema == nil || json.Unmarshal(encode(schema), &model) != nil {
		return nil, fail("schema")
	}
	resolved, e := model.Resolve(nil)
	if e != nil {
		return nil, fail("schema")
	}
	if e = resolved.Validate(obj); e != nil {
		return nil, fail("arguments")
	}
	return obj, nil
}
func (s *session) call(ctx context.Context, info Inspection, c Call, vars []Variable) (Result, error) {
	var result Result
	if !c.Confirmed {
		return result, fail("confirm")
	}
	started := time.Now()
	var body any
	var err error
	switch c.Kind {
	case "tool", "prompt":
		choices := info.Tools
		if c.Kind == "prompt" {
			choices = info.Prompts
		}
		i := slices.IndexFunc(choices, func(v Capability) bool { return v.Name == c.Name })
		if i < 0 {
			return result, fail("unknown")
		}
		params, e := validateInput(choices[i].Schema, c.Input)
		if e != nil {
			return result, e
		}
		if c.Kind == "tool" {
			r, e := s.peer.CallTool(ctx, &mcp.CallToolParams{Name: c.Name, Arguments: params})
			body, err = r, e
			if r != nil {
				result.Failed = r.IsError
			}
		} else {
			args := map[string]string{}
			for k, v := range params {
				arg, ok := v.(string)
				if !ok {
					return result, fail("arguments")
				}
				args[k] = arg
			}
			body, err = s.peer.GetPrompt(ctx, &mcp.GetPromptParams{Name: c.Name, Arguments: args})
		}
	case "resource":
		if !slices.ContainsFunc(info.Resources, func(r Capability) bool { return c.Name == r.URI }) {
			return result, fail("unknown")
		}
		body, err = s.peer.ReadResource(ctx, &mcp.ReadResourceParams{URI: c.Name})
	default:
		return result, fail("unknown")
	}
	if err != nil {
		return result, protocolError(err)
	}
	raw, e := json.MarshalIndent(body, "", "  ")
	if e != nil || len(raw) > MaxFile {
		return result, fail("limit")
	}
	raw, e = redactResult(raw, vars)
	if e != nil {
		return result, e
	}
	result.Body = string(raw)
	result.MS = time.Since(started).Milliseconds()
	return result, nil
}
