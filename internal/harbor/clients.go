package harbor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/tidwall/gjson"
	"github.com/tidwall/jsonc"
)

type Object = map[string]any
type Adapter struct {
	ID         string                       `json:"id"`
	Name       string                       `json:"name"`
	Path       string                       `json:"path"`
	Root       string                       `json:"root"`
	Format     string                       `json:"format"`
	Transports []string                     `json:"transports"`
	Binary     string                       `json:"-"`
	Markers    []string                     `json:"-"`
	Convert    func(Server) (Object, error) `json:"-"`
}
type Client struct {
	Adapter
	Detected bool     `json:"detected"`
	Exists   bool     `json:"exists"`
	Keys     []string `json:"keys"`
	Problem  string   `json:"problem,omitempty"`
}

func Adapters(home, config string, getenv func(string) string) []Adapter {
	join := filepath.Join
	codex := nonempty(getenv("CODEX_HOME"), join(home, ".codex"))
	copilot := nonempty(getenv("COPILOT_HOME"), join(home, ".copilot"))
	claude := join(home, ".claude.json")
	if v := getenv("CLAUDE_CONFIG_DIR"); v != "" {
		claude = join(v, ".claude.json")
	}
	gemini := join(home, ".gemini", "settings.json")
	full := []string{"stdio", "http", "sse"}
	adapters := []Adapter{
		{"codex", "OpenAI Codex", join(codex, "config.toml"), "mcp_servers", "toml", []string{"stdio", "http"}, "codex", []string{codex}, nil},
		{"desktop", "Claude Desktop", join(config, "Claude", "claude_desktop_config.json"), "mcpServers", "json", []string{"stdio"}, "", []string{join(config, "Claude")}, nil},
		{"claude", "Claude Code", claude, "mcpServers", "json", full, "claude", []string{join(home, ".claude")}, nil},
		{"cursor", "Cursor", join(home, ".cursor", "mcp.json"), "mcpServers", "json", full, "cursor", []string{join(home, ".cursor"), join(config, "Cursor")}, nil},
		{"vscode", "VS Code · Copilot", join(copilot, "mcp-config.json"), "mcpServers", "json", full, "code", []string{join(config, "Code")}, nil},
		{"gemini", "Gemini CLI", gemini, "mcpServers", "json", full, "gemini", []string{join(home, ".gemini")}, nil},
		{"vscode-local", "VS Code · Local", join(config, "Code", "User", "mcp.json"), "servers", "jsonc", full, "code", []string{join(config, "Code")}, nil},
	}
	return append(adapters, extraAdapters(home, config)...)
}

// Client entries for local services that need credentials use a local launcher.
// It reads the encrypted catalog without starting the UI or exposing a secret in argv.
func RunLauncher(id string) error {
	dir, e := DataDir()
	if e != nil {
		return e
	}
	return runLauncherAt(dir, id)
}
func runLauncherAt(dir, id string) error {
	v, e := openVault(dir, systemKeys{})
	if e != nil {
		return e
	}
	d, e := v.load()
	v.db.Close()
	if e != nil {
		return e
	}
	return launch(d, dir, id)
}
func launch(d *Database, dir, id string) error {
	for _, p := range d.Profiles {
		if s := p.server(id); s != nil {
			if s.Transport != "stdio" || s.Review || len(s.missing()) != 0 || validate(*s) != nil {
				return fail("review")
			}
			c, e := commandFor(*s, dir)
			if e != nil {
				return e
			}
			cmd := c.process(context.Background(), s.Vars)
			cmd.Dir, e = workDir(dir, id)
			if e != nil {
				return e
			}
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = io.Discard
			if e = runOwned(cmd); e != nil {
				return fail("exited")
			}
			return nil
		}
	}
	return fail("unknown")
}
func (a Adapter) entry(s Server) (Object, error) {
	if e := validate(s); e != nil {
		return nil, e
	}
	if !slices.Contains(a.Transports, s.Transport) {
		return nil, fail("unsupported")
	}
	if s.Review {
		return nil, fail("review")
	}
	if len(s.missing()) > 0 {
		return nil, fail("missing")
	}
	if s.Transport != "stdio" && slices.ContainsFunc(s.Vars, func(v Variable) bool { return v.Value != "" }) {
		return nil, fail("remoteSecret")
	}
	if a.Convert != nil {
		return a.Convert(s.display())
	}
	o := Object{}
	if s.Transport == "stdio" {
		cmd := Command{s.Command, s.Args}
		if s.Builtin != "" || s.Package != nil || len(s.Vars) > 0 {
			if s.Package != nil && s.Package.Slot == "" {
				return nil, fail("reinstall")
			}
			exe, e := os.Executable()
			if e != nil {
				return nil, fail("command")
			}
			cmd = Command{exe, []string{"--launch", s.ID}}
			if s.Builtin != "" {
				cmd.Args = []string{"--builtin", s.Builtin}
			}
		} else if runtime.GOOS == "windows" && (s.Command == "npx" || s.Command == "npm") {
			resolved, e := resolve(s.Command, s.Args...)
			if e != nil {
				return nil, e
			}
			cmd = resolved
		}
		o["command"] = cmd.File
		o["args"] = append([]string{}, cmd.Args...)
	} else if a.ID == "gemini" && s.Transport == "http" {
		o["httpUrl"] = s.URL
	} else {
		o["url"] = s.URL
	}
	// Gemini CLI treats an untyped URL as Streamable HTTP, even on /sse.
	if a.ID == "claude" || strings.HasPrefix(a.ID, "vscode") || (a.ID == "gemini" && s.Transport == "sse") {
		o["type"] = s.Transport
	}
	// VS Code's deprecated editor-managed Local client normalizes SSE
	// entries to http. It negotiates HTTP first and then falls back to SSE.
	if a.ID == "vscode-local" && s.Transport == "sse" {
		o["type"] = "http"
	}
	if a.ID == "vscode" {
		o["tools"] = []string{"*"}
	}
	return o, nil
}
func readConfig(path string) ([]byte, os.FileMode, bool, error) {
	if !filepath.IsAbs(path) {
		return nil, 0, false, fail("unsafePath")
	}
	f, e := os.Lstat(path)
	if os.IsNotExist(e) {
		return nil, 0600, false, nil
	}
	if e != nil {
		return nil, 0, false, fail("read")
	}
	if !f.Mode().IsRegular() || f.Size() > MaxFile {
		return nil, 0, false, fail("unsafePath")
	}
	data, e := os.ReadFile(path)
	if e != nil || len(data) > MaxFile {
		return nil, 0, false, fail("read")
	}
	return data, f.Mode().Perm(), true, nil
}
func rejectDuplicates(d *json.Decoder, depth int) error {
	if depth > 120 {
		return fail("format")
	}
	tok, e := d.Token()
	if e != nil {
		return e
	}
	if tok == json.Delim('{') || tok == json.Delim('[') {
		seen := map[string]bool{}
		for d.More() {
			if tok == json.Delim('{') {
				t, e := d.Token()
				k, ok := t.(string)
				if e != nil || !ok || seen[k] {
					return fail("format")
				}
				seen[k] = true
			}
			if e := rejectDuplicates(d, depth+1); e != nil {
				return e
			}
		}
		_, e = d.Token()
	}
	return e
}

var bom = []byte{0xef, 0xbb, 0xbf}

func (a Adapter) decode(src []byte) (Object, error) {
	obj := Object{}
	raw := bytes.TrimPrefix(src, bom)
	if a.Format == "toml" {
		if toml.Unmarshal(raw, &obj) != nil {
			return nil, fail("format")
		}
	} else {
		if a.Format == "jsonc" {
			raw = jsonc.ToJSON(raw)
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if rejectDuplicates(dec, 0) != nil {
			return nil, fail("format")
		}
		dec = json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if dec.Decode(&obj) != nil || obj == nil || dec.Decode(new(any)) != io.EOF {
			return nil, fail("format")
		}
	}
	if _, exists := obj[a.Root]; exists {
		if _, ok := obj[a.Root].(Object); !ok {
			return nil, fail("format")
		}
	}
	return obj, nil
}
func (h *Hub) Clients() []Client {
	clients := []Client{}
	for _, a := range h.clients {
		row := Client{Adapter: a, Keys: []string{}}
		b, _, exists, e := readConfig(a.Path)
		row.Exists = exists
		row.Detected = exists
		if a.Binary != "" {
			if _, e := locate(a.Binary); e == nil {
				row.Detected = true
			}
		}
		for _, p := range a.Markers {
			if f, e := os.Stat(p); e == nil && f.IsDir() {
				row.Detected = true
			}
		}
		if e != nil {
			row.Problem = e.Error()
		} else if exists {
			if obj, e := a.decode(b); e != nil {
				row.Problem = e.Error()
			} else {
				entries, _ := obj[a.Root].(Object)
				for k := range entries {
					if clean(k, 150) {
						row.Keys = append(row.Keys, k)
					}
				}
				slices.Sort(row.Keys)
			}
		}
		clients = append(clients, row)
	}
	return clients
}
func (a Adapter) merge(src []byte, exists bool, servers []Server) ([]byte, string, error) {
	if !exists && a.Format != "toml" {
		src = []byte("{}\n")
	}
	before, e := a.decode(src)
	if e != nil {
		return nil, "", e
	}
	values, present := before[a.Root].(Object)
	if !present {
		values = Object{}
	}
	additions := Object{}
	for _, s := range servers {
		entry, e := a.entry(s)
		if e != nil {
			return nil, "", e
		}
		if v, ok := values[s.Key]; ok {
			if !bytes.Equal(encode(entry), encode(v)) {
				return nil, "", fail("conflict")
			}
		} else {
			additions[s.Key] = entry
		}
	}
	if len(additions) == 0 {
		return src, "", nil
	}
	var next []byte
	var preview string
	nl := "\n"
	if bytes.Contains(src, []byte("\r\n")) {
		nl = "\r\n"
	}
	if a.Format == "toml" {
		buf, e := toml.Marshal(Object{a.Root: additions})
		if e != nil {
			return nil, "", fail("format")
		}
		preview = strings.TrimPrefix(string(buf), "["+a.Root+"]\n")
		next = append(slices.Clone(src), []byte(nl+strings.ReplaceAll(preview, "\n", nl))...)
	} else {
		// Insert after the opening brace. Existing fields, comments, number
		// formatting, order and trailing commas stay byte-for-byte untouched.
		raw := bytes.TrimPrefix(src, bom)
		offset := len(src) - len(raw)
		if a.Format == "jsonc" {
			raw = jsonc.ToJSON(raw)
		}
		obj := gjson.ParseBytes(raw)
		fields := Object{a.Root: additions}
		indent := "  "
		if present {
			obj = gjson.GetBytes(raw, a.Root)
			fields = additions
			indent = "    "
		}
		if !obj.IsObject() {
			return nil, "", fail("format")
		}
		at := offset + obj.Index + 1
		if !present {
			at = offset + bytes.IndexByte(raw, '{') + 1
		}
		buf, _ := json.MarshalIndent(fields, "", "  ")
		flat := strings.TrimSuffix(strings.TrimPrefix(string(buf), "{\n"), "\n}")
		prefix := strings.TrimPrefix(indent, "  ")
		preview = prefix + strings.ReplaceAll(flat, "\n", "\n"+prefix)
		part := nl + strings.ReplaceAll(preview, "\n", nl)
		if len(obj.Map()) > 0 {
			part += ","
		}
		part += nl + prefix
		next = append(append(slices.Clone(src[:at]), part...), src[at:]...)
	}
	if len(next) > MaxFile {
		return nil, "", fail("limit")
	}
	parsed, e := a.decode(next)
	if e != nil {
		return nil, "", fail("format")
	}
	merged, ok := parsed[a.Root].(Object)
	if !ok {
		return nil, "", fail("format")
	}
	for k, v := range additions {
		if !bytes.Equal(encode(merged[k]), encode(v)) {
			return nil, "", fail("format")
		}
		delete(merged, k)
	}
	if !present {
		delete(parsed, a.Root)
	}
	if !reflect.DeepEqual(before, parsed) {
		return nil, "", fail("format")
	}
	return next, preview, nil
}
func atomicReplace(path string, data []byte, mode os.FileMode, expected string) error {
	parent := filepath.Dir(path)
	if e := os.MkdirAll(parent, 0700); e != nil {
		return fail("write")
	}
	tmp, e := os.CreateTemp(parent, ".harbor-*.tmp")
	if e != nil {
		return fail("write")
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, e = tmp.Write(data); e != nil || tmp.Chmod(mode) != nil || tmp.Sync() != nil || tmp.Close() != nil {
		return fail("write")
	}
	b, _, exists, e := readConfig(path)
	if e != nil || fileHash(b, exists) != expected {
		return fail("drift")
	}
	if !exists {
		if os.Link(tmp.Name(), path) != nil {
			return fail("write")
		}
		return nil
	}
	if os.Rename(tmp.Name(), path) != nil {
		return fail("write")
	}
	return nil
}
func fileHash(data []byte, exists bool) string {
	if !exists {
		return "absent"
	}
	return digest(data)
}

type Diff struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Path    string `json:"path"`
	Added   string `json:"added"`
	Created bool   `json:"created"`
	Problem string `json:"problem,omitempty"`
}
type Plan struct {
	Token   string `json:"token"`
	Changes []Diff `json:"changes"`
	Ready   bool   `json:"ready"`
	files   []backup
}
type backup struct {
	ID       string      `json:"id"`
	When     int64       `json:"when"`
	Client   string      `json:"client"`
	Path     string      `json:"path"`
	Existed  bool        `json:"existed"`
	Mode     os.FileMode `json:"mode"`
	Data     []byte      `json:"data,omitempty"`
	After    string      `json:"after"`
	Added    string      `json:"added"`
	Restored bool        `json:"restored"`
	Removal  bool        `json:"removal,omitempty"`
	Changed  bool        `json:"changed,omitempty"`
	next     []byte
}

func (h *Hub) plan(ids, clients []string) (Plan, error) {
	var servers []Server
	result := Plan{Ready: true, Changes: []Diff{}}
	if len(ids) == 0 || len(clients) == 0 || len(clients) > len(h.clients) {
		return result, fail("invalid")
	}
	for _, id := range ids {
		s := h.d.active().server(id)
		if s == nil {
			return result, fail("unknown")
		}
		servers = append(servers, *s)
	}
	signature := fmt.Sprint(h.d.Revision)
	seen := map[string]bool{}
	for _, id := range clients {
		i := slices.IndexFunc(h.clients, func(a Adapter) bool { return a.ID == id })
		if i < 0 || seen[id] {
			return result, fail("invalid")
		}
		seen[id] = true
		a := h.clients[i]
		raw, mode, exists, e := readConfig(a.Path)
		var patch string
		var next []byte
		if e == nil {
			next, patch, e = a.merge(raw, exists, servers)
		}
		change := Diff{ID: id, Name: a.Name, Path: a.Path, Added: patch, Created: !exists}
		if e != nil {
			change.Problem = e.Error()
			result.Ready = false
		} else if patch != "" {
			result.files = append(result.files, backup{ID: newID(), When: now(), Client: id, Path: a.Path, Existed: exists, Mode: mode, Data: raw, Added: patch, After: digest(next), next: next})
		}
		signature += id + digest([]byte(a.Path)) + fileHash(raw, exists) + digest(next)
		result.Changes = append(result.Changes, change)
	}
	result.Token = digest([]byte(signature))
	result.Ready = result.Ready && len(result.files) > 0
	return result, nil
}
func (h *Hub) Sync(ids, clients []string, approvedToken string) (Plan, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	plan, e := h.plan(ids, clients)
	if e != nil || approvedToken == "" {
		return plan, e
	}
	if plan.Token != approvedToken {
		return Plan{}, fail("drift")
	}
	if !plan.Ready {
		return Plan{}, fail("conflict")
	}
	for _, b := range plan.files {
		if e := h.v.save("backup:"+b.ID, b); e != nil {
			return Plan{}, e
		}
	}
	for i, b := range plan.files {
		if e := atomicReplace(b.Path, b.next, b.Mode, fileHash(b.Data, b.Existed)); e != nil {
			partial := false
			for j := i - 1; j >= 0; j-- {
				if h.undo(plan.files[j]) != nil {
					partial = true
				}
			}
			if partial {
				return Plan{}, fail("partial")
			}
			return Plan{}, e
		}
	}
	h.v.log("", "sync", "ok", "", 0)
	return plan, nil
}
func (h *Hub) Backups() ([]backup, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	keys, e := h.v.keys("backup:")
	if e != nil {
		return nil, e
	}
	out := []backup{}
	for _, k := range keys {
		var b backup
		if e = h.v.read(k, &b); e != nil {
			return nil, e
		}
		if b.Restored {
			continue
		}
		raw, _, exists, e := readConfig(b.Path)
		if e == nil && fileHash(raw, exists) == fileHash(b.Data, b.Existed) {
			continue
		}
		b.Changed = e != nil || fileHash(raw, exists) != b.After
		b.Data = nil
		out = append(out, b)
	}
	return out, nil
}
func (h *Hub) undo(b backup) error {
	if b.Restored || !slices.ContainsFunc(h.clients, func(a Adapter) bool { return b.Client == a.ID && b.Path == a.Path }) {
		return fail("unknown")
	}
	raw, _, exists, e := readConfig(b.Path)
	if e != nil || fileHash(raw, exists) != b.After {
		return fail("drift")
	}
	if b.Existed {
		e = atomicReplace(b.Path, b.Data, b.Mode, b.After)
	} else if os.Remove(b.Path) != nil {
		e = fail("write")
	}
	if e != nil {
		return e
	}
	b.Restored = true
	return h.v.save("backup:"+b.ID, b)
}
func (h *Hub) Restore(id string, accepted bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !accepted {
		return fail("confirm")
	}
	var b backup
	if !idRE.MatchString(id) || h.v.read("backup:"+id, &b) != nil {
		return fail("noBackup")
	}
	if e := h.undo(b); e != nil {
		return e
	}
	h.v.log("", "restore", "ok", b.Client, 0)
	return nil
}
