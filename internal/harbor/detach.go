package harbor

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/jsonc"
)

// DetachPlan contains only names previously added by us. In particular it
// never contains foreign fields from the live client configuration.
type DetachPlan struct {
	Token string   `json:"token"`
	Keys  []string `json:"keys"`
}

// Recover the original addition set from an encrypted, app-generated diff.
// Existing (including pre-1.0) backups do not need a schema migration.
func (a Adapter) additions(b backup) (Object, bool, error) {
	before := Object{}
	var err error
	if b.Existed {
		before, err = a.decode(b.Data)
		if err != nil {
			return nil, false, err
		}
	}
	prior, hadRoot := before[a.Root].(Object)
	var patch Object
	if a.Format == "toml" {
		var parsed Object
		parsed, err = a.decode([]byte(b.Added))
		patch, _ = parsed[a.Root].(Object)
	} else {
		d := json.NewDecoder(strings.NewReader("{" + b.Added + "}"))
		d.UseNumber()
		err = d.Decode(&patch)
		if !hadRoot {
			patch, _ = patch[a.Root].(Object)
		}
	}
	if err != nil || len(patch) == 0 {
		return nil, false, fail("drift")
	}
	for k := range patch {
		if _, existed := prior[k]; existed || !keyRE.MatchString(k) {
			return nil, false, fail("drift")
		}
	}
	return patch, hadRoot, nil
}

// Cut only the exact members being detached and redundant delimiters. Use
// jsonc's length-preserving normalization for offsets but copy original bytes.
func (a Adapter) cutJSON(src []byte, patch Object) ([]byte, error) {
	raw := bytes.TrimPrefix(src, bom)
	offset := len(src) - len(raw)
	normalized := raw
	if a.Format == "jsonc" {
		normalized = jsonc.ToJSON(raw)
	}
	root := gjson.GetBytes(normalized, a.Root)
	if !root.IsObject() {
		return nil, fail("drift")
	}
	removed, kept, cursor, last := 0, 0, 0, root.Index+1
	next := make([]byte, 0, len(src))
	next = append(next, src[:offset]...)
	bad := false
	cut := func(i, j int) {
		if i < cursor || j < i || j > len(raw) {
			bad = true
			return
		}
		next = append(next, raw[cursor:i]...)
		cursor = j
	}
	root.ForEach(func(k, v gjson.Result) bool {
		_, drop := patch[k.String()]
		end := v.Index + len(v.Raw)
		if k.Index < last || end < k.Index || end > len(raw) {
			bad = true
			return false
		}
		if drop || kept == 0 {
			if comma := bytes.IndexByte(normalized[last:k.Index], ','); comma >= 0 {
				cut(last+comma, last+comma+1)
			}
		}
		if drop {
			// Interior comments belong to the user. Decline to discard them.
			if !bytes.Equal(raw[k.Index:end], normalized[k.Index:end]) {
				bad = true
				return false
			}
			cut(k.Index, end)
			removed++
		} else {
			kept++
		}
		last = end
		return !bad
	})
	end := root.Index + len(root.Raw) - 1
	if bad || last > end || removed != len(patch) {
		return nil, fail("drift")
	}
	if kept == 0 && a.Format == "jsonc" {
		// The trailing comma was blanked in normalized. Parse just this tail
		// without its closing brace to distinguish commas inside comments.
		if i := bytes.IndexByte(jsonc.ToJSON(raw[last:end]), ','); i >= 0 {
			cut(last+i, last+i+1)
		}
	}
	return append(next, raw[cursor:]...), nil
}

func (a Adapter) detach(raw []byte, b backup) ([]byte, []string, error) {
	patch, hadRoot, e := a.additions(b)
	if e != nil {
		return nil, nil, e
	}
	want, e := a.decode(raw)
	if e != nil {
		return nil, nil, e
	}
	entries, _ := want[a.Root].(Object)
	keys := []string{}
	for k, v := range patch {
		if !reflect.DeepEqual(v, entries[k]) {
			return nil, nil, fail("drift")
		}
		delete(entries, k)
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var next []byte
	if a.Format == "toml" {
		// TOML is append-only. Only remove an intact unique generated block.
		nl := "\n"
		if bytes.Contains(b.Data, []byte("\r\n")) {
			nl = "\r\n"
		}
		block := []byte(nl + strings.ReplaceAll(b.Added, "\n", nl))
		if bytes.Count(raw, block) != 1 {
			return nil, nil, fail("drift")
		}
		next = bytes.Replace(raw, block, nil, 1)
		if !hadRoot && len(entries) == 0 {
			delete(want, a.Root)
		}
	} else {
		next, e = a.cutJSON(raw, patch)
		if e != nil {
			return nil, nil, e
		}
	}
	parsed, e := a.decode(next)
	if e != nil || !reflect.DeepEqual(want, parsed) {
		return nil, nil, fail("drift")
	}
	return next, keys, nil
}

// Detach is separate from exact restoration. The preview binds the approval
// to both file hashes and the backup. Re-read and verify again at commit.
func (h *Hub) Detach(id, approval string) (DetachPlan, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var plan DetachPlan
	var b backup
	if !idRE.MatchString(id) || h.v.read("backup:"+id, &b) != nil || b.Restored || b.Removal {
		return plan, fail("noBackup")
	}
	i := slices.IndexFunc(h.clients, func(a Adapter) bool { return a.ID == b.Client && a.Path == b.Path })
	if i < 0 {
		return plan, fail("unknown")
	}
	raw, mode, exists, e := readConfig(b.Path)
	if e != nil || !exists {
		return plan, fail("drift")
	}
	next, keys, e := h.clients[i].detach(raw, b)
	if e != nil {
		return plan, e
	}
	plan = DetachPlan{Token: digest(encode([]string{id, b.Path, digest(raw), digest(next), mode.String()})), Keys: keys}
	if approval == "" {
		return plan, nil
	}
	if approval != plan.Token {
		return DetachPlan{}, fail("drift")
	}
	redo := backup{ID: newID(), When: now(), Client: b.Client, Path: b.Path, Existed: true, Mode: mode, Data: raw, Added: strings.Join(keys, ", "), After: digest(next), Removal: true}
	if e = h.v.save("backup:"+redo.ID, redo); e != nil {
		return DetachPlan{}, e
	}
	if e = atomicReplace(b.Path, next, mode, digest(raw)); e != nil {
		return DetachPlan{}, e
	}
	b.Restored = true
	if e = h.v.save("backup:"+id, b); e != nil {
		return DetachPlan{}, fail("partial")
	}
	h.v.log("", "detach", "ok", b.Client, 0)
	return plan, nil
}
