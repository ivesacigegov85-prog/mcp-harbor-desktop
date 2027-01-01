package harbor

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
)

type Requirements struct {
	Source    string   `json:"source"`
	Engine    string   `json:"engine"`
	Platforms []string `json:"platforms"`
	License   string   `json:"license"`
	Latest    string   `json:"latest"`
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
			} `json:"engines"`
			OS      []string `json:"os"`
			License any      `json:"license"`
			Bin     any      `json:"bin"`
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
		need("npm")
		if !fits(meta.Engine, node.Version) {
			plan.Issues = append(plan.Issues, "engine")
		}
		platform := runtime.GOOS
		if platform == "windows" {
			platform = "win32"
		}
		if !supportsOS(meta.Platforms, platform) {
			plan.Issues = append(plan.Issues, "platform")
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
	if !ok || task.active != h.d.Active || now()-task.at > 300000 || task.revision != h.d.Revision {
		h.mu.Unlock()
		return Server{}, fail("drift")
	}
	cfg := task.cfg
	id := cfg.ID
	if h.busy[id] {
		h.mu.Unlock()
		return Server{}, fail("busy")
	}
	h.busy[id] = true
	h.mu.Unlock()
	installed := false
	defer func() {
		if !installed && cfg.Package.Kind != "oci" {
			_ = cleanupPackage(h.v.path, id, cfg.Package.Slot)
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.busy, id)
		if !installed && !h.closed {
			h.v.log(id, "install", "error", "installFailed", 0)
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	if cfg.Package.Kind != "oci" {
		if _, e := os.Lstat(task.plan.Folder); !os.IsNotExist(e) || os.MkdirAll(task.plan.Folder, 0700) != nil {
			return Server{}, fail("storage")
		}
	}
	for _, c := range task.plan.Commands {
		cmd := c.process(ctx, nil)
		if cfg.Package.Kind != "oci" {
			cmd.Dir = task.plan.Folder
		}
		if e := runOwned(cmd); e != nil {
			return Server{}, fail("installFailed")
		}
	}
	if _, e := commandFor(cfg, h.v.path); e != nil {
		return Server{}, e
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	d := clone(h.d)
	if d.Active != task.active {
		return Server{}, fail("drift")
	}
	p := d.active()
	if old := p.server(id); old != nil {
		*old = cfg
	} else {
		if len(p.Servers) >= 250 {
			return Server{}, fail("limit")
		}
		if slices.ContainsFunc(p.Servers, func(s Server) bool { return strings.EqualFold(s.Key, cfg.Key) }) {
			return Server{}, fail("conflict")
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
func (h *Hub) Updates(ctx context.Context) map[string]string {
	h.mu.Lock()
	servers := clone(h.d.active().Servers)
	h.mu.Unlock()
	problems := map[string]string{}
	for _, s := range servers {
		if s.Package == nil {
			continue
		}
		m, e := metadata(ctx, publicClient(), *s.Package, true)
		if e != nil {
			problems[s.ID] = e.Error()
			continue
		}
		old, a := semver.NewVersion(s.Package.Version)
		latest, b := semver.NewVersion(m.Latest)
		if a != nil || b != nil {
			problems[s.ID] = "manual"
			continue
		}
		h.mu.Lock()
		if current := h.d.active().server(s.ID); current != nil && current.signature() == s.signature() {
			st := h.status[s.ID]
			st.Update = ""
			if latest.GreaterThan(old) {
				st.Update = m.Latest
			}
			h.status[s.ID] = st
		}
		h.mu.Unlock()
	}
	return problems
}
