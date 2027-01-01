package harbor

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"time"
)

// The UI can select registered actions and target identifiers. File paths,
// shell commands for installation, and destinations come from the backend.
type Request struct {
	Revision  *int        `json:"revision"`
	Launch    []string    `json:"launch"`
	Model     string      `json:"model"`
	Target    string      `json:"target"`
	ID        string      `json:"id"`
	IDs       []string    `json:"ids"`
	Clients   []string    `json:"clients"`
	Token     string      `json:"token"`
	Confirmed bool        `json:"confirmed"`
	Name      string      `json:"name"`
	Input     string      `json:"input"`
	Source    string      `json:"source"`
	Cursor    string      `json:"cursor"`
	Popular   bool        `json:"popular"`
	Server    Server      `json:"server"`
	Call      Call        `json:"call"`
	Prefs     Preferences `json:"prefs"`
}
type Response struct {
	Value any    `json:"value"`
	Error string `json:"error,omitempty"`
}

func (h *Hub) Dispatch(ctx context.Context, action, raw string) (out Response) {
	defer func() {
		if recover() != nil {
			out = Response{Error: "internal"}
		}
	}()
	var req Request
	if len(raw) > MaxFile*2 || json.Unmarshal([]byte(raw), &req) != nil {
		return Response{Error: "invalid"}
	}
	value, e := h.invoke(ctx, action, req)
	if e != nil {
		code := e.Error()
		if !keyRE.MatchString(code) || len(code) > 32 {
			code = "internal"
		}
		return Response{Error: code}
	}
	return Response{Value: value}
}
func (h *Hub) invoke(ctx context.Context, action string, r Request) (any, error) {
	switch action {
	case "assistant":
		return h.Assist(ctx, r)
	case "assistantKey":
		return nil, h.assistantKey(r.ID, r.Input, r.Confirmed)
	case "view":
		return h.View()
	case "opened":
		h.opened.Do(func() { h.v.log("", "opened", "info", "", 0) })
		return nil, nil
	case "clients":
		return h.Clients(), nil
	case "events":
		return h.v.events(1000)
	case "preferences":
		return nil, h.ChangePrefs(r.Prefs)
	case "save":
		return h.Save(r.Server, r.Confirmed)
	case "builtin":
		s := BuiltIn(r.Name)
		s.ID = ""
		return h.Save(s, true)
	case "remove":
		return nil, h.Remove(r.ID, r.Confirmed)
	case "start", "restart", "stop", "check":
		return h.Run(ctx, r.ID, action, r.Confirmed)
	case "toolIndex":
		return h.toolIndex(r.ID)
	case "inspect":
		return h.Inspect(r.ID)
	case "call":
		return h.Call(ctx, r.Call)
	case "rollback":
		return nil, h.Rollback(r.ID, r.Confirmed)
	case "snapshot":
		return nil, h.Snapshot(r.Name)
	case "restoreSnapshot":
		if r.Revision == nil {
			return nil, fail("drift")
		}
		return h.restoreSnapshot(r.ID, r.Confirmed, r.Revision)
	case "profile":
		return nil, h.Profile(r.ID, r.Name)
	case "export":
		b, e := h.Export()
		return string(b), e
	case "import":
		file, err := h.Import([]byte(r.Input), r.Confirmed)
		if err != nil || r.Confirmed {
			return file, err
		}
		return previewMigration(file), nil
	case "sync":
		return h.Sync(r.IDs, r.Clients, r.Token)
	case "detach":
		return h.Detach(r.ID, r.Token)
	case "backups":
		return h.Backups()
	case "restore":
		return nil, h.Restore(r.ID, r.Confirmed)
	case "runtimes":
		return Runtimes(ctx), nil
	case "saveSearch", "forgetSearch":
		return nil, h.savedSearch(r.ID, r.Input, action == "saveSearch")
	case "bookmark", "unbookmark":
		return nil, h.Bookmark(r.ID, r.Source, r.Name, action == "bookmark")
	case "sources":
		names := []string{}
		for name := range h.sources {
			names = append(names, name)
		}
		slices.Sort(names)
		return names, nil
	case "catalog":
		return h.catalog(ctx, r.ID)
	case "clearCatalog":
		return nil, h.clearCatalog(r.ID, r.Confirmed)
	case "search":
		return h.Search(ctx, nonempty(r.Source, "official"), strings.TrimSpace(r.Input), r.Cursor, r.Popular)
	case "repository":
		v := Listing{}
		v.Repository.URL = r.Input
		enrich(ctx, publicClient(), &v)
		return Object{"stars": v.Stars, "license": v.License}, nil
	case "metadata":
		if r.Server.Package == nil {
			return nil, fail("package")
		}
		return metadata(ctx, publicClient(), *r.Server.Package, false)
	case "prepare":
		return h.Prepare(ctx, r.Server)
	case "install":
		return h.Install(ctx, r.Token, r.Confirmed)
	case "cancelInstall":
		return nil, h.CancelInstall(r.Token)
	case "updates":
		return h.Updates(ctx), nil
	case "doctor":
		return h.doctor(ctx, r.IDs, r.Confirmed, r.Revision, append([]string{}, r.Launch...))
	default:
		return nil, fail("unknown")
	}
}

type ToolLabel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Quick search only reads the last successful inspection. It never wakes
// a server, fetches fresh metadata, or copies schemas or descriptions.
func (h *Hub) toolIndex(profile string) ([]ToolLabel, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || profile != h.d.Active {
		return nil, fail("drift")
	}
	labels := []ToolLabel{}
	for _, s := range h.d.active().Servers {
		if session := h.running[s.ID]; session != nil {
			for _, tool := range session.info.Tools {
				if len(labels) >= 4096 {
					return labels, nil
				}
				if clean(tool.Name, 240) && tool.Name != "" {
					labels = append(labels, ToolLabel{s.ID, tool.Name})
				}
			}
		}
	}
	return labels, nil
}

type Finding struct {
	ID        string   `json:"id"`
	Transport string   `json:"transport"`
	Problem   string   `json:"problem"`
	Missing   []string `json:"missing"`
	Protocol  string   `json:"protocol"`
	Version   string   `json:"version"`
	Tools     int      `json:"tools"`
	HasTools  bool     `json:"hasTools"`
	MS        int64    `json:"ms"`
}
type Report struct {
	When     int64             `json:"when"`
	Platform string            `json:"platform"`
	Version  string            `json:"version"`
	Results  []Finding         `json:"results"`
	Runtimes []Runtime         `json:"runtimes"`
	Clients  map[string]string `json:"clients"`
}

func (h *Hub) Doctor(ctx context.Context, ids []string, approved bool) (Report, error) {
	return h.doctor(ctx, ids, approved, nil, nil)
}

// The desktop supplies an explicit launch list. A server that disconnected
// after the user reviewed the dialog must not silently be launched again.
func (h *Hub) doctor(ctx context.Context, ids []string, approved bool, revision *int, launch []string) (Report, error) {
	if !approved {
		return Report{}, fail("confirm")
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	h.mu.Lock()
	if revision != nil && h.reviewRevision != *revision {
		h.mu.Unlock()
		return Report{}, fail("drift")
	}
	p := clone(h.d.active())
	h.mu.Unlock()
	for _, id := range ids {
		if p.server(id) == nil {
			return Report{}, fail("drift")
		}
	}
	report := Report{When: now(), Platform: platformID(), Version: Version, Results: []Finding{}, Clients: map[string]string{}}
	runtimes := make(chan []Runtime, 1)
	go func() { runtimes <- Runtimes(ctx) }()
	for _, c := range h.Clients() {
		if c.Problem != "" {
			report.Clients[c.ID] = c.Problem
		} else if c.Exists {
			report.Clients[c.ID] = "ok"
		} else {
			report.Clients[c.ID] = "absent"
		}
	}
	// Preserve profile order while bounding the number of simultaneous launches.
	targets := slices.DeleteFunc(p.Servers, func(s Server) bool { return len(ids) > 0 && !slices.Contains(ids, s.ID) })
	report.Results = make([]Finding, len(targets))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 3)
	for i, s := range targets {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			report.Results[i] = h.checkApproved(ctx, s, launch == nil || s.Builtin != "" || slices.Contains(launch, s.ID))
		})
	}
	wg.Wait()
	report.Runtimes = <-runtimes
	for i := range report.Runtimes {
		report.Runtimes[i].Path = ""
	}
	h.v.log("", "doctor", "info", "", 0)
	return report, nil
}

func (h *Hub) checkServer(ctx context.Context, s Server) Finding {
	return h.checkApproved(ctx, s, true)
}
func (h *Hub) checkApproved(ctx context.Context, s Server, launch bool) Finding {
	row := Finding{ID: s.ID, Transport: s.Transport, Missing: s.missing()}
	if s.Review {
		row.Problem = "review"
		return row
	}
	if ctx.Err() != nil {
		row.Problem = "notChecked"
		return row
	}
	begin := time.Now()
	info, e := h.run(ctx, s.ID, "check", launch, s.signature())
	row.MS = time.Since(begin).Milliseconds()
	if e != nil {
		row.Problem = e.Error()
		return row
	}
	row.Protocol = info.Protocol
	if clean(info.Version, 100) && !slices.ContainsFunc(s.Vars, func(v Variable) bool { return v.Value != "" && strings.Contains(info.Version, v.Value) }) {
		row.Version = info.Version
	}
	row.Tools = len(info.Tools)
	row.HasTools = info.HasTools
	return row
}
