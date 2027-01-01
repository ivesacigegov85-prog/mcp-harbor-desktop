package harbor

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
)

// A service may echo just the credential portion of an Authorization header.
// Treat it as protected in addition to the complete configured value.
func protectedValues(vars []Variable) []string {
	out := []string{}
	for _, v := range vars {
		if v.Value == "" {
			continue
		}
		out = append(out, v.Value)
		if strings.EqualFold(v.Name, "authorization") {
			if _, value, ok := strings.Cut(v.Value, " "); ok && strings.TrimSpace(value) != "" {
				out = append(out, strings.TrimSpace(value))
			}
		}
	}
	slices.SortFunc(out, func(a, b string) int { return len(b) - len(a) })
	return out
}

// Prevent an accidental paste of a stored secret into free-form search or
// assistant input, including values from another profile or an older snapshot.
// Called with the hub lock held. No value or match detail goes to the renderer.
func (d *Database) includesProtected(inputs ...string) bool {
	matches := func(values []string) bool {
		for _, input := range inputs {
			if input != "" && carriesProtected(input, values) {
				return true
			}
		}
		return false
	}
	for _, k := range d.AssistantKeys {
		if k != "" && matches([]string{k}) {
			return true
		}
	}
	server := func(s Server) bool { return len(s.Vars) > 0 && matches(protectedValues(s.Vars)) }
	for _, p := range d.Profiles {
		if slices.ContainsFunc(p.Servers, server) {
			return true
		}
	}
	for _, snapshot := range d.Snapshots {
		if slices.ContainsFunc(snapshot.Servers, server) {
			return true
		}
	}
	for _, versions := range d.Verified {
		for _, version := range versions {
			if server(version.Server) {
				return true
			}
		}
	}
	return false
}

func carriesProtected(s string, values []string) bool {
	for _, v := range values {
		if s == v || len(v) >= 4 && strings.Contains(s, v) {
			return true
		}
	}
	return false
}

// Treat capability metadata, including schema defaults and property names, as
// untrusted. Refuse the session rather than changing an executable tool schema.
func checkMetadata(raw []byte, values []string) error {
	if len(values) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	for dec.InputOffset() < int64(len(raw)) {
		tok, e := dec.Token()
		if e != nil {
			return fail("format")
		}
		if s, ok := tok.(string); ok && carriesProtected(s, values) {
			return fail("sensitive")
		}
	}
	return nil
}

func redactField(value any, protected []string) any {
	switch x := value.(type) {
	case map[string]any:
		for k, v := range x {
			if carriesProtected(k, protected) {
				delete(x, k)
				continue
			}
			x[k] = redactField(v, protected)
		}
	case []any:
		for i, v := range x {
			x[i] = redactField(v, protected)
		}
	case string:
		for _, v := range protected {
			if x == v {
				return "[redacted]"
			}
			if len(v) >= 4 {
				x = strings.ReplaceAll(x, v, "[redacted]")
			}
		}
		return x
	}
	return value
}

// Redact individual JSON strings after decoding escapes. Replacing arbitrary
// bytes in serialized JSON can invalidate the message or change numeric data.
func redactResult(raw []byte, vars []Variable) ([]byte, error) {
	values := protectedValues(vars)
	if len(values) == 0 {
		return raw, nil
	}
	var value any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if dec.Decode(&value) != nil {
		return nil, fail("format")
	}
	safe, err := json.MarshalIndent(redactField(value, values), "", "  ")
	if err != nil || len(safe) > MaxFile {
		return nil, fail("limit")
	}
	return safe, nil
}

// Discard registry-supplied protected values before a listing reaches the
// renderer or a cache. Variable and header defaults are never used.
func scrubListing(item *Listing) {
	clearValues := func(fields []Field, all bool) {
		for i, f := range fields {
			if all || f.Secret || !clean(f.Value, 4096) {
				fields[i].Value = ""
			}
		}
	}
	for i := range item.Packages {
		p := &item.Packages[i]
		clearValues(p.Env, true)
		clearValues(p.Transport.Headers, true)
		clearValues(p.Args, false)
		clearValues(p.Runtime, false)
	}
	for i := range item.Remotes {
		clearValues(item.Remotes[i].Headers, true)
	}
	item.Remotes = slices.DeleteFunc(item.Remotes, func(v Remote) bool { return !validEndpoint(v.URL) })
}
