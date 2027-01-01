package harbor

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"
)

type Hub struct {
	reviewRevision int
	opened         sync.Once
	cancelInstall  map[string]context.CancelFunc
	installGroup   sync.WaitGroup
	updateEpoch    uint64
	cacheEpoch     uint64
	mu             sync.Mutex
	v              *vault
	d              *Database
	running        map[string]*session
	status         map[string]Status
	busy           map[string]bool
	clients        []Adapter
	closed         bool
	installs       map[string]prepared
	sources        map[string]Registry
}
type Status struct {
	State           string   `json:"state"`
	Started         int64    `json:"started,omitempty"`
	Checked         int64    `json:"checked,omitempty"`
	Protocol        string   `json:"protocol,omitempty"`
	Version         string   `json:"version,omitempty"`
	Error           string   `json:"error,omitempty"`
	Errors          int      `json:"errors"`
	Count           int      `json:"count"`
	MS              int64    `json:"ms"`
	PID             int32    `json:"pid,omitempty"`
	CPU             *float64 `json:"cpu,omitempty"`
	RSS             *uint64  `json:"rss,omitempty"`
	Previous        int64    `json:"previous,omitempty"`
	Update          string   `json:"update,omitempty"`
	UpdateIssue     string   `json:"updateIssue,omitempty"`
	UpdateChecked   int64    `json:"updateChecked,omitempty"`
	PreviousVersion string   `json:"previousVersion,omitempty"`
	Missing         []string `json:"missing,omitempty"`
}
type View struct {
	Revision        int               `json:"revision"`
	SavedSearches   []string          `json:"savedSearches,omitempty"`
	AssistantKeySet bool              `json:"assistantKeySet"`
	Version         string            `json:"version"`
	Platform        string            `json:"platform"`
	Active          string            `json:"active"`
	Prefs           Preferences       `json:"prefs"`
	Profiles        []Profile         `json:"profiles"`
	Snapshots       []Snapshot        `json:"snapshots"`
	Servers         []Server          `json:"servers"`
	Stats           map[string]Status `json:"stats"`
	Events          []Event           `json:"events"`
}

func Open() (*Hub, error) {
	dir, e := DataDir()
	if e != nil {
		return nil, e
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return nil, fail("storage")
	}
	return newHub(dir, systemKeys{}, Adapters(home, filepath.Dir(dir), os.Getenv))
}
func newHub(dir string, ks KeyStore, clients []Adapter) (*Hub, error) {
	v, e := openVault(dir, ks)
	if e != nil {
		return nil, e
	}
	d, e := v.load()
	if e != nil {
		v.db.Close()
		return nil, e
	}
	h := &Hub{v: v, d: d, reviewRevision: d.Revision, running: map[string]*session{}, busy: map[string]bool{}, status: map[string]Status{}, clients: clients, installs: map[string]prepared{}, sources: Registries()}
	return h, nil
}
func (h *Hub) Close() {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	for _, cancel := range h.cancelInstall {
		cancel()
	}
	clear(h.installs)
	h.stopAll()
	h.mu.Unlock()
	h.installGroup.Wait()
	h.v.db.Close()
}
func (h *Hub) preferences() Preferences { h.mu.Lock(); defer h.mu.Unlock(); return h.d.Prefs }
func (h *Hub) UseTray() bool            { return h.preferences().Tray }
func (h *Hub) English() bool            { return h.preferences().Language != "zh" }
func (h *Hub) commit(next *Database) error {
	if h.closed {
		return fail("storage")
	}
	next.Revision++
	if e := h.v.save("catalog", next); e != nil {
		return e
	}
	// Theme, language, bookmarks and health results are independent of
	// the server set displayed in a diagnosis or snapshot preview.
	if next.Active != h.d.Active || !reflect.DeepEqual(next.active().Servers, h.d.active().Servers) {
		h.reviewRevision = next.Revision
	}
	h.d = next
	return nil
}
func (h *Hub) View() (View, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	result := View{Revision: h.reviewRevision, SavedSearches: slices.Clone(h.d.SavedSearches[h.d.Active]), AssistantKeySet: h.d.AssistantKeys[h.d.Active] != "", Version: Version, Platform: platformID(), Active: h.d.Active, Prefs: h.d.Prefs, Profiles: []Profile{}, Snapshots: []Snapshot{}, Servers: []Server{}, Stats: map[string]Status{}}
	for _, p := range h.d.Profiles {
		p.Servers = nil
		if p.ID != h.d.Active {
			p.Saved = nil
		} else {
			p.Saved = slices.Clone(p.Saved)
		}
		result.Profiles = append(result.Profiles, p)
	}
	for _, s := range h.d.Snapshots {
		if s.ProfileID == h.d.Active {
			s.Servers = nil
			result.Snapshots = append(result.Snapshots, s)
		}
	}
	for _, s := range h.d.active().Servers {
		st := h.status[s.ID]
		if st.State == "" {
			st.State = "stopped"
		}
		if h.busy[s.ID] {
			st.State = "busy"
		}
		st.Missing = s.missing()
		if prev := h.d.previous(s); prev != nil {
			st.Previous = prev.When
			if prev.Server.Package != nil {
				st.PreviousVersion = prev.Server.Package.Version
			}
		}
		if peer := h.running[s.ID]; peer != nil {
			st.Started = peer.started
			if p := peer.proc; p != nil {
				st.PID = p.Pid
				if cpu, e := p.Percent(0); e == nil {
					st.CPU = &cpu
				}
				if mem, e := p.MemoryInfo(); e == nil {
					st.RSS = &mem.RSS
				}
			}
		}
		result.Servers = append(result.Servers, s.display())
		result.Stats[s.ID] = st
	}
	events, e := h.v.events(12)
	result.Events = events
	return result, e
}
func (h *Hub) remember(id string, info Inspection, running bool) {
	st := h.status[id]
	st.State = "stopped"
	if running {
		st.State = "running"
	}
	st.Checked = info.Checked
	st.Count = len(info.Tools)
	st.Version = info.Version
	st.Protocol = info.Protocol
	st.MS = info.MS
	st.Error = ""
	h.status[id] = st
}
func (h *Hub) recordFailure(id string, e error) {
	st := h.status[id]
	st.State = "error"
	st.Error = e.Error()
	st.Errors++
	st.Checked = now()
	h.status[id] = st
	h.v.log(id, "error", "error", st.Error, 0)
}
func (h *Hub) stop(id string) {
	if s := h.running[id]; s != nil {
		delete(h.running, id)
		s.close()
		h.v.log(id, "stop", "info", "", 0)
	}
	st := h.status[id]
	st.State = "stopped"
	st.Error = ""
	h.status[id] = st
}
func (h *Hub) stopAll() {
	for id := range h.running {
		h.stop(id)
	}
}
func (h *Hub) monitor(id string, p *session) {
	go h.watch(id, p, time.Minute)
	_ = p.peer.Wait()
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.running[id] == p && !h.closed {
		delete(h.running, id)
		p.cancel()
		h.recordFailure(id, fail("exited"))
	}
}

// Refresh connected sessions only. Ignore a result made stale by an
// intervening stop, edit or manual check.
func (h *Hub) watch(id string, p *session, period time.Duration) {
	tick := time.NewTicker(period)
	defer tick.Stop()
	for {
		select {
		case <-p.done:
			return
		case <-tick.C:
			h.refreshLive(id, p)
		}
	}
}
func (h *Hub) refreshLive(id string, p *session) {
	h.mu.Lock()
	if h.closed || h.running[id] != p || h.busy[id] {
		h.mu.Unlock()
		return
	}
	checked := p.info.Checked
	h.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	info, e := p.inspect(ctx, true)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || h.running[id] != p || h.busy[id] || checked != p.info.Checked {
		return
	}
	if e != nil {
		h.stop(id)
		h.recordFailure(id, e)
		return
	}
	p.info = info
	h.remember(id, info, true)
}

// Run reserves only this server while network or child I/O is in flight.
func (h *Hub) Run(ctx context.Context, id, op string, approved bool) (Inspection, error) {
	return h.run(ctx, id, op, approved, "")
}
func (h *Hub) run(ctx context.Context, id, op string, approved bool, expected string) (Inspection, error) {
	h.mu.Lock()
	zero := Inspection{}
	s := h.d.active().server(id)
	if s == nil || h.closed {
		h.mu.Unlock()
		return zero, fail("unknown")
	}
	if expected != "" && (s.Review || s.signature() != expected) {
		h.mu.Unlock()
		return zero, fail("drift")
	}
	if h.busy[id] {
		h.mu.Unlock()
		return zero, fail("busy")
	}
	if op == "stop" {
		h.stop(id)
		h.mu.Unlock()
		return zero, nil
	}
	if !slices.Contains([]string{"start", "check", "restart"}, op) {
		h.mu.Unlock()
		return zero, fail("invalid")
	}
	if s.Review && !approved {
		h.mu.Unlock()
		return zero, fail("review")
	}
	if op == "restart" && s.Builtin == "" && !approved {
		h.mu.Unlock()
		return zero, fail("confirm")
	}
	if op == "restart" {
		h.stop(id)
	}
	before := h.running[id]
	if before == nil && s.Builtin == "" && !approved {
		h.mu.Unlock()
		return zero, fail("confirm")
	}
	if op == "start" && before != nil {
		info := before.info
		h.mu.Unlock()
		return info, nil
	}
	h.busy[id] = true
	cfg := clone(*s)
	cfg.Review = false
	h.mu.Unlock()
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	var info Inspection
	var err error
	peer := before
	if peer == nil {
		peer, err = connect(ctx, cfg, h.v.path)
		if err == nil {
			info = peer.info
		}
	} else {
		info, err = peer.inspect(ctx, true)
	}
	if before == nil && peer != nil && op == "check" {
		peer.close()
		peer = nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.busy, id)
	if h.closed || h.running[id] != before {
		if before == nil && peer != nil {
			peer.close()
		}
		return zero, fail("exited")
	}
	if err != nil {
		if before != nil {
			h.stop(id)
		}
		h.recordFailure(id, err)
		return zero, err
	}
	good := h.d.Verified[id]
	if s.Review || len(good) == 0 || good[0].Server.signature() != cfg.signature() {
		next := clone(h.d)
		next.active().server(id).Review = false
		next.markGood(cfg)
		if err = h.commit(next); err != nil {
			if before == nil && peer != nil {
				peer.close()
			}
			return zero, err
		}
	}
	if peer != nil {
		peer.info = info
		h.running[id] = peer
		if before == nil {
			go h.monitor(id, peer)
		}
	}
	h.remember(id, info, peer != nil)
	h.v.log(id, op, "ok", "", time.Since(start).Milliseconds())
	return info, nil
}
func (h *Hub) Inspect(id string) (Inspection, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if p := h.running[id]; p != nil {
		return p.info, nil
	}
	return Inspection{}, fail("stopped")
}
func (h *Hub) Call(ctx context.Context, c Call) (Result, error) {
	h.mu.Lock()
	peer := h.running[c.ID]
	if peer == nil {
		h.mu.Unlock()
		return Result{}, fail("stopped")
	}
	if h.busy[c.ID] {
		h.mu.Unlock()
		return Result{}, fail("busy")
	}
	info := peer.info
	vars := h.d.active().server(c.ID).Vars
	h.busy[c.ID] = true
	h.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	result, err := peer.call(ctx, info, c, vars)
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.busy, c.ID)
	if !h.closed && c.Confirmed {
		level := "ok"
		if err != nil || result.Failed {
			level = "error"
			st := h.status[c.ID]
			st.Errors++
			h.status[c.ID] = st
		}
		if slices.Contains([]string{"resource", "tool", "prompt"}, c.Kind) {
			label := c.Name
			if c.Kind == "resource" || slices.ContainsFunc(vars, func(v Variable) bool {
				return v.Value != "" && strings.Contains(label, v.Value)
			}) {
				label = ""
			}
			h.v.log(c.ID, c.Kind, level, label, result.MS)
		}
	}
	return result, err
}
func (h *Hub) Save(input Server, confirmed bool) (Server, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	next := clone(h.d)
	p := next.active()
	dest := p.server(input.ID)
	if input.ID != "" && dest == nil {
		return Server{}, fail("unknown")
	}
	if h.busy[input.ID] {
		return Server{}, fail("busy")
	}
	if dest == nil {
		if len(p.Servers) >= 250 {
			return Server{}, fail("limit")
		}
		input.ID = newID()
		if input.Package != nil {
			return Server{}, fail("package")
		}
	} else {
		input.Package = dest.Package
		if dest.Builtin != input.Builtin {
			return Server{}, fail("invalid")
		}
		mergeVariables(&input, *dest)
	}
	if dest == nil {
		mergeVariables(&input, Server{})
	}
	input.Key = strings.TrimSpace(input.Key)
	input.Name = strings.TrimSpace(input.Name)
	if e := validate(input); e != nil {
		return Server{}, e
	}
	for _, s := range p.Servers {
		if s.ID != input.ID && strings.EqualFold(s.Key, input.Key) {
			return Server{}, fail("conflict")
		}
	}
	changed := dest == nil || input.signature() != dest.signature()
	if changed && input.Builtin == "" && !confirmed {
		return Server{}, fail("confirm")
	}
	input.Review = dest != nil && dest.Review && !confirmed
	if dest == nil {
		p.Servers = append(p.Servers, input)
	} else {
		*dest = input
	}
	if e := h.commit(next); e != nil {
		return Server{}, e
	}
	if changed {
		h.stop(input.ID)
		delete(h.status, input.ID)
	}
	h.v.log(input.ID, "save", "ok", "", 0)
	return input.display(), nil
}
func (h *Hub) Remove(id string, approved bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !approved {
		return fail("confirm")
	}
	if h.busy[id] {
		return fail("busy")
	}
	next := clone(h.d)
	p := next.active()
	i := slices.IndexFunc(p.Servers, func(s Server) bool { return s.ID == id })
	if i < 0 {
		return fail("unknown")
	}
	managed := p.Servers[i].Package
	p.Servers = slices.Delete(p.Servers, i, i+1)
	delete(next.Verified, id)
	if e := h.commit(next); e != nil {
		return e
	}
	h.stop(id)
	delete(h.status, id)
	h.v.log(id, "remove", "info", "", 0)
	if managed != nil && managed.Kind != "oci" {
		return cleanupPackage(h.v.path, id, "")
	}
	return nil
}
func (h *Hub) Rollback(id string, approved bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !approved {
		return fail("confirm")
	}
	if h.busy[id] {
		return fail("busy")
	}
	next := clone(h.d)
	s := next.active().server(id)
	if s == nil {
		return fail("unknown")
	}
	prev := next.previous(*s)
	if prev == nil {
		return fail("noBackup")
	}
	cfg := prev.Server
	cfg.Group = s.Group
	cfg.Tags = s.Tags
	cfg.Favorite = s.Favorite
	cfg.Name = s.Name
	cfg.Key = s.Key
	*s = cfg
	if e := h.commit(next); e != nil {
		return e
	}
	h.stop(id)
	delete(h.status, id)
	h.v.log(id, "rollback", "ok", "", 0)
	return nil
}
func (h *Hub) ChangePrefs(p Preferences) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !localeRE.MatchString(p.Language) || !slices.Contains([]string{"light", "dark", "system"}, p.Theme) {
		return fail("invalid")
	}
	d := clone(h.d)
	d.Prefs = p
	return h.commit(d)
}
