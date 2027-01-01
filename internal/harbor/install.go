package harbor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Masterminds/semver/v3"
)

// npm accepts a single label or an array for operating system and CPU.
type npmLabels []string

func (v *npmLabels) UnmarshalJSON(raw []byte) error {
	if len(raw) > 0 && raw[0] == '"' {
		var label string
		if err := json.Unmarshal(raw, &label); err != nil {
			return err
		}
		*v = []string{label}
		return nil
	}
	return json.Unmarshal(raw, (*[]string)(v))
}

type Requirements struct {
	Source        string   `json:"source"`
	Engine        string   `json:"engine"`
	Platforms     []string `json:"platforms"`
	Architectures []string `json:"architectures"`
	NpmEngine     string   `json:"npmEngine,omitempty"`
	License       string   `json:"license"`
	Latest        string   `json:"latest"`
}
type InstallPlan struct {
	Token    string       `json:"token"`
	Commands []Command    `json:"commands"`
	Folder   string       `json:"folder"`
	Meta     Requirements `json:"meta"`
	Runtimes []Runtime    `json:"runtimes"`
	Issues   []string     `json:"issues"`
	Server   Server       `json:"server"`
}
type prepared struct {
	plan     InstallPlan
	cfg      Server
	active   string
	revision int
	at       int64
}

func metadata(ctx context.Context, cli *http.Client, p Package, latest bool) (Requirements, error) {
	var m Requirements
	if !p.valid() {
		return m, fail("package")
	}
	switch p.Kind {
	case "npm":
		var doc struct {
			Version string `json:"version"`
			Engines struct {
				Node string `json:"node"`
				Npm  string `json:"npm"`
			} `json:"engines"`
			OS      npmLabels `json:"os"`
			CPU     npmLabels `json:"cpu"`
			License any       `json:"license"`
			Bin     any       `json:"bin"`
		}
		version := p.Version
		if latest {
			version = "latest"
		}
		m.Source = "https://registry.npmjs.org/" + url.PathEscape(p.Name) + "/" + version
		if e := fetchJSON(ctx, cli, m.Source, &doc); e != nil {
			return m, e
		}
		if doc.Bin == nil || !latest && doc.Version != p.Version {
			return m, fail("entry")
		}
		m.Latest = doc.Version
		m.Engine = doc.Engines.Node
		m.Platforms = doc.OS
		m.Architectures = doc.CPU
		m.NpmEngine = doc.Engines.Npm
		m.License, _ = doc.License.(string)
	case "pypi":
		var doc struct {
			Info struct {
				Version string `json:"version"`
				Python  string `json:"requires_python"`
				License string `json:"license_expression"`
			} `json:"info"`
		}
		m.Source = "https://pypi.org/pypi/" + p.Name
		if !latest {
			m.Source += "/" + p.Version
		}
		m.Source += "/json"
		if e := fetchJSON(ctx, cli, m.Source, &doc); e != nil {
			return m, e
		}
		m.Latest = doc.Info.Version
		m.Engine = doc.Info.Python
		m.License = doc.Info.License
	case "oci":
		m.Source = "https://" + p.Name + ":" + p.Version
		if !strings.Contains(strings.Split(p.Name, "/")[0], ".") {
			m.Source = "https://hub.docker.com/r/" + p.Name
		}
		if latest {
			return m, fail("manual")
		}
	}
	return m, nil
}
func fits(engine, version string) bool {
	if engine == "" {
		return true
	}
	v, e := semver.NewVersion(strings.TrimPrefix(strings.TrimPrefix(version, "Python "), "v"))
	if e != nil {
		return false
	}
	rule, e := semver.NewConstraint(strings.ReplaceAll(engine, "==", "="))
	return e == nil && rule.Check(v)
}
func buildInstall(ctx context.Context, dir string, s Server, meta Requirements, runtimes []Runtime) InstallPlan {
	p := *s.Package
	plan := InstallPlan{Token: newID(), Server: s.display(), Meta: meta, Folder: p.dir(dir, s.ID), Commands: []Command{}, Runtimes: []Runtime{}, Issues: []string{}}
	find := func(name string) Runtime {
		for _, v := range runtimes {
			if v.Name == name {
				return v
			}
		}
		return Runtime{Name: name}
	}
	need := func(name string) Runtime {
		v := find(name)
		plan.Runtimes = append(plan.Runtimes, v)
		if !v.Available {
			plan.Issues = append(plan.Issues, "dependency")
		}
		return v
	}
	add := func(file string, args ...string) {
		cmd, e := resolve(file, args...)
		if e != nil {
			plan.Issues = append(plan.Issues, e.Error())
			return
		}
		plan.Commands = append(plan.Commands, cmd)
	}
	root := plan.Folder
	switch p.Kind {
	case "npm":
		node := need("node")
		npm := need("npm")
		if !fits(meta.Engine, node.Version) || !fits(meta.NpmEngine, npm.Version) {
			plan.Issues = append(plan.Issues, "engine")
		}
		platform := runtime.GOOS
		if platform == "windows" {
			platform = "win32"
		}
		if !supportsOS(meta.Platforms, platform) {
			plan.Issues = append(plan.Issues, "platform")
		}
		if len(meta.Architectures) > 0 && node.Available && (node.Arch == "" || !supportsOS(meta.Architectures, node.Arch)) {
			plan.Issues = append(plan.Issues, "architecture")
		}
		add("npm", "install", "--prefix", root, "--registry=https://registry.npmjs.org/", "--ignore-scripts", "--no-audit", "--no-fund", "--omit=dev", "--engine-strict", "--save-exact", "--", p.Name+"@"+p.Version)
	case "pypi":
		name := "python3"
		if !find(name).Available {
			name = "python"
		}
		python := need(name)
		if !fits(meta.Engine, python.Version) {
			plan.Issues = append(plan.Issues, "engine")
		}
		if find("uv").Available {
			need("uv")
			add("uv", "venv", "--python", python.Path, root)
			add("uv", "pip", "install", "--python", venvBin(root, "python"), "--default-index", "https://pypi.org/simple", "--only-binary", ":all:", p.Name+"=="+p.Version)
		} else {
			add(name, "-m", "venv", root)
			plan.Commands = append(plan.Commands, Command{venvBin(root, "python"), []string{"-m", "pip", "--isolated", "install", "--index-url", "https://pypi.org/simple", "--only-binary", ":all:", p.Name + "==" + p.Version}})
		}
	case "oci":
		plan.Folder = "Docker"
		if need("docker").Available {
			c, e := resolve("docker", "info", "--format", "{{.OSType}}")
			check, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			if e != nil || c.process(check, nil).Run() != nil {
				plan.Issues = append(plan.Issues, "docker")
			}
		}
		add("docker", "pull", p.Name+":"+p.Version)
	}
	return plan
}
func (h *Hub) Prepare(ctx context.Context, input Server) (InstallPlan, error) {
	h.mu.Lock()
	d := clone(h.d)
	h.mu.Unlock()
	empty := InstallPlan{}
	if input.Package == nil {
		return empty, fail("package")
	}
	if input.ID == "" && len(d.active().Servers) >= 250 {
		return empty, fail("limit")
	}
	if input.ID != "" {
		old := d.active().server(input.ID)
		if old == nil || old.Package == nil || old.Package.Name != input.Package.Name || old.Package.Kind != input.Package.Kind {
			return empty, fail("unknown")
		}
		mergeVariables(&input, *old)
	} else {
		input.ID = newID()
	}
	for _, s := range d.active().Servers {
		if strings.EqualFold(s.Key, input.Key) && s.ID != input.ID {
			return empty, fail("conflict")
		}
	}
	input.Package.Slot = newID()
	input.Review = false
	if e := validate(input); e != nil {
		return empty, e
	}
	meta, e := metadata(ctx, publicClient(), *input.Package, false)
	if e != nil {
		return empty, e
	}
	plan := buildInstall(ctx, h.v.path, input, meta, Runtimes(ctx))
	if len(plan.Issues) > 0 {
		plan.Token = ""
		return plan, nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || d.Active != h.d.Active || d.Revision != h.d.Revision {
		return empty, fail("drift")
	}
	for k, v := range h.installs {
		if now()-v.at > 300000 {
			delete(h.installs, k)
		}
	}
	if len(h.installs) > 12 {
		clear(h.installs)
	}
	h.installs[plan.Token] = prepared{plan, input, d.Active, d.Revision, now()}
	return plan, nil
}
func (h *Hub) Install(ctx context.Context, token string, approved bool) (Server, error) {
	if !approved {
		return Server{}, fail("confirm")
	}
	h.mu.Lock()
	task, ok := h.installs[token]
	delete(h.installs, token)
	if h.closed || !ok || task.active != h.d.Active || now()-task.at > 300000 || task.revision != h.d.Revision {
		h.mu.Unlock()
		return Server{}, fail("drift")
	}
	cfg := task.cfg
	id := cfg.ID
	if h.busy[id] {
		h.mu.Unlock()
		return Server{}, fail("busy")
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	if h.cancelInstall == nil {
		h.cancelInstall = map[string]context.CancelFunc{}
	}
	h.cancelInstall[token] = cancel
	h.installGroup.Add(1)
	h.busy[id] = true
	h.mu.Unlock()
	installed, created := false, false
	defer h.installGroup.Done()
	defer cancel()
	defer func() {
		if !installed && created {
			_ = cleanupPackage(h.v.path, id, cfg.Package.Slot)
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.busy, id)
		delete(h.cancelInstall, token)
		if !installed && !h.closed {
			if ctx.Err() == context.Canceled {
				h.v.log(id, "cancelInstall", "info", "", 0)
			} else {
				h.v.log(id, "install", "error", "installFailed", 0)
			}
		}
	}()
	if cfg.Package.Kind != "oci" {
		// A collision must never remove a directory that was not created by
		// this invocation, even when an installation is canceled.
		if err := createPackageDir(h.v.path, cfg); err != nil {
			return Server{}, err
		}
		created = true
	}
	for _, c := range task.plan.Commands {
		cmd := c.process(ctx, nil)
		if cfg.Package.Kind != "oci" {
			cmd.Dir = task.plan.Folder
		}
		if e := runOwned(cmd); e != nil {
			if ctx.Err() == context.Canceled {
				return Server{}, fail("cancelled")
			}
			return Server{}, fail("installFailed")
		}
	}
	if ctx.Err() == context.Canceled {
		return Server{}, fail("cancelled")
	}
	if _, e := commandFor(cfg, h.v.path); e != nil {
		return Server{}, e
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || ctx.Err() == context.Canceled {
		return Server{}, fail("cancelled")
	}
	if ctx.Err() != nil {
		return Server{}, fail("installFailed")
	}
	delete(h.cancelInstall, token)
	d := clone(h.d)
	if d.Active != task.active {
		return Server{}, fail("drift")
	}
	p := d.active()
	if slices.ContainsFunc(p.Servers, func(s Server) bool { return s.ID != id && strings.EqualFold(s.Key, cfg.Key) }) {
		return Server{}, fail("conflict")
	}
	if old := p.server(id); old != nil {
		*old = cfg
	} else {
		if len(p.Servers) >= 250 {
			return Server{}, fail("limit")
		}
		p.Servers = append(p.Servers, cfg)
	}
	if e := h.commit(d); e != nil {
		return Server{}, e
	}
	installed = true
	h.stop(id)
	delete(h.status, id)
	h.v.log(id, "install", "ok", cfg.Package.Kind, 0)
	return cfg.display(), nil
}

// A token identifies one approved operation, never an arbitrary process.
func (h *Hub) CancelInstall(token string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	cancel := h.cancelInstall[token]
	if cancel == nil {
		return fail("drift")
	}
	cancel()
	return nil
}

func (h *Hub) Updates(ctx context.Context) map[string]string {
	h.mu.Lock()
	servers := clone(h.d.active().Servers)
	h.updateEpoch++
	epoch := h.updateEpoch
	h.mu.Unlock()
	problems := map[string]string{}
	cli := publicClient()
	var wg sync.WaitGroup
	// Keep a small bound on registry traffic from large libraries.
	slots := make(chan struct{}, 4)
	for _, s := range servers {
		if s.Package == nil || s.Package.Slot == "" || s.Review {
			continue
		}
		if ctx.Err() != nil {
			break
		}
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			update, issue := "", ""
			m, err := metadata(ctx, cli, *s.Package, true)
			if err != nil {
				issue = err.Error()
			} else {
				old, a := semver.NewVersion(s.Package.Version)
				latest, b := semver.NewVersion(m.Latest)
				candidate := *s.Package
				candidate.Version = m.Latest
				if a != nil || b != nil || !candidate.valid() {
					issue = "manual"
				} else if latest.GreaterThan(old) {
					update = m.Latest
				}
			}
			h.mu.Lock()
			defer h.mu.Unlock()
			current := h.d.active().server(s.ID)
			if h.closed || epoch != h.updateEpoch || current == nil || current.signature() != s.signature() || current.Review {
				return
			}
			st := h.status[s.ID]
			st.Update, st.UpdateIssue, st.UpdateChecked = update, issue, now()
			h.status[s.ID] = st
			if issue != "" {
				problems[s.ID] = issue
			}
		})
	}
	wg.Wait()
	return problems
}
