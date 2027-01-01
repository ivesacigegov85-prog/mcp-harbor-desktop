package harbor

import (
	"bytes"
	"encoding/json"
	"io"
	"slices"
	"strings"
)

func validLabel(name string) bool { return strings.TrimSpace(name) != "" && clean(name, 100) }
func (h *Hub) Profile(id, name string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.busy) > 0 {
		return fail("busy")
	}
	d := clone(h.d)
	if id == "" {
		if !validLabel(name) || len(d.Profiles) >= 32 {
			return fail("invalid")
		}
		for _, p := range d.Profiles {
			if strings.EqualFold(name, p.Name) {
				return fail("conflict")
			}
		}
		id = newID()
		d.Profiles = append(d.Profiles, Profile{ID: id, Name: name, Servers: []Server{}})
	}
	d.Active = id
	if d.active() == nil {
		return fail("unknown")
	}
	if err := h.commit(d); err != nil {
		return err
	}
	h.stopAll()
	h.v.log("", "switch", "info", "", 0)
	return nil
}
func (d *Database) snapshot(name string) {
	row := Snapshot{newID(), d.Active, name, now(), clone(d.active().Servers)}
	d.Snapshots = append([]Snapshot{row}, d.Snapshots[:min(39, len(d.Snapshots))]...)
}
func (h *Hub) Snapshot(name string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !validLabel(name) {
		return fail("invalid")
	}
	d := clone(h.d)
	d.snapshot(name)
	if e := h.commit(d); e != nil {
		return e
	}
	h.v.log("", "snapshot", "ok", "", 0)
	return nil
}

type Change struct {
	Key            string  `json:"key"`
	Before         *Server `json:"before,omitempty"`
	After          *Server `json:"after,omitempty"`
	SecretsChanged bool    `json:"secretsChanged"`
}

func compare(a, b []Server) []Change {
	mapping := map[string]Server{}
	out := []Change{}
	for _, v := range b {
		mapping[v.Key] = v
	}
	for _, v := range a {
		other, ok := mapping[v.Key]
		delete(mapping, v.Key)
		if ok && bytes.Equal(encode(v), encode(other)) {
			continue
		}
		vv := v.display()
		item := Change{Key: v.Key, Before: &vv}
		if ok {
			n := other.display()
			item.After = &n
			item.SecretsChanged = !bytes.Equal(encode(v.Vars), encode(other.Vars))
		}
		out = append(out, item)
	}
	for _, v := range b {
		if _, ok := mapping[v.Key]; ok {
			n := v.display()
			out = append(out, Change{Key: v.Key, After: &n})
		}
	}
	return out
}
func (h *Hub) RestoreSnapshot(id string, apply bool) ([]Change, error) {
	return h.restoreSnapshot(id, apply, nil)
}

// A preview is only valid against the exact revision the user reviewed.
func (h *Hub) restoreSnapshot(id string, apply bool, revision *int) ([]Change, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if revision != nil && *revision != h.reviewRevision {
		return nil, fail("drift")
	}
	if len(h.busy) > 0 {
		return nil, fail("busy")
	}
	d := clone(h.d)
	for _, v := range d.Snapshots {
		if v.ID == id && v.ProfileID == d.Active {
			changes := compare(d.active().Servers, v.Servers)
			if apply && len(changes) > 0 {
				d.snapshot("Before restore")
				d.active().Servers = clone(v.Servers)
				if e := h.commit(d); e != nil {
					return nil, e
				}
				h.stopAll()
				h.status = map[string]Status{}
				h.v.log("", "restore", "ok", "", 0)
			}
			return changes, nil
		}
	}
	return nil, fail("unknown")
}

type Migration struct {
	Saved   []Bookmark `json:"saved,omitempty"`
	Format  string     `json:"format"`
	From    string     `json:"from"`
	Name    string     `json:"name"`
	Servers []Server   `json:"servers"`
}

// Exports are intentionally lossy. A variable that had any value must be
// rebound on the destination. Absolute paths and ordinary arguments remain
// visible for review. Keys, launch approvals and package paths never travel.
func (h *Hub) Export() ([]byte, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	p := h.d.active()
	file := Migration{Format: "mcp-harbor/1", From: platformID(), Name: p.Name, Servers: []Server{}, Saved: slices.Clone(p.Saved)}
	for _, s := range p.Servers {
		if e := validate(s); e != nil {
			return nil, e
		}
		clean := s.display()
		clean.ID = ""
		clean.Review = true
		for i, v := range clean.Vars {
			clean.Vars[i].Required = v.Required || v.Set
			clean.Vars[i].Set = false
		}
		if clean.Package != nil {
			clean.Package.Slot = ""
		}
		file.Servers = append(file.Servers, clean)
	}
	data, e := json.MarshalIndent(file, "", "  ")
	if e != nil || len(data) > MaxFile {
		return nil, fail("limit")
	}
	for _, s := range p.Servers {
		for _, v := range s.Vars {
			if len(v.Value) > 4 {
				quoted := encode(v.Value)
				if bytes.Contains(data, quoted[1:len(quoted)-1]) {
					return nil, fail("sensitive")
				}
			}
		}
	}
	return data, nil
}
func readMigration(b []byte) (Migration, error) {
	var file Migration
	if len(b) > MaxFile {
		return file, fail("limit")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	if rejectDuplicates(dec, 0) != nil {
		return Migration{}, fail("format")
	}
	dec = json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if dec.Decode(&file) != nil || dec.Decode(new(any)) != io.EOF || file.Format != "mcp-harbor/1" || !validLabel(file.Name) || !clean(file.From, 80) || file.Servers == nil || len(file.Servers) > 250 {
		return Migration{}, fail("format")
	}
	if e := checkBookmarks(file.Saved); e != nil {
		return Migration{}, e
	}
	keys := map[string]bool{}
	for i := range file.Servers {
		s := &file.Servers[i]
		s.ID = newID()
		s.Review = true
		if s.Package != nil {
			s.Package.Slot = ""
		}
		for j, v := range s.Vars {
			if v.Value != "" {
				return Migration{}, fail("sensitive")
			}
			s.Vars[j].Set = false
		}
		if e := validate(*s); e != nil {
			return Migration{}, e
		}
		*s = s.display()
		key := strings.ToLower(s.Key)
		if keys[key] {
			return Migration{}, fail("conflict")
		}
		keys[key] = true
	}
	return file, nil
}
func (h *Hub) Import(b []byte, approved bool) (Migration, error) {
	f, e := readMigration(b)
	if e != nil {
		return Migration{}, e
	}
	if !approved {
		return f, nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.busy) > 0 {
		return Migration{}, fail("busy")
	}
	if len(h.d.Profiles) >= 32 {
		return Migration{}, fail("limit")
	}
	d := clone(h.d)
	label := f.Name
	if slices.ContainsFunc(d.Profiles, func(p Profile) bool { return strings.EqualFold(p.Name, label) }) {
		label = string([]rune(label)[:min(24, len([]rune(label)))]) + " · " + newID()[:5]
	}
	d.Active = newID()
	d.Profiles = append(d.Profiles, Profile{ID: d.Active, Name: label, Servers: f.Servers, Saved: f.Saved})
	if err := h.commit(d); err != nil {
		return Migration{}, err
	}
	h.stopAll()
	h.v.log("", "import", "ok", "", 0)
	return f, nil
}
