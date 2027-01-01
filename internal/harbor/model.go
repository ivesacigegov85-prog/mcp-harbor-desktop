// Package harbor owns the local catalog, protocol sessions and client transactions.
package harbor

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	Product = "MCP Harbor Desktop"
	Version = "1.2.0"
	MaxFile = 4 << 20
)

func newID() string          { var b [16]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func now() int64             { return time.Now().UnixMilli() }
func fail(code string) error { return errors.New(code) }
func encode(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
func clone[T any](v T) T {
	var c T
	if err := json.Unmarshal(encode(v), &c); err != nil {
		panic(err)
	}
	return c
}
func nonempty(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

type Variable struct {
	Name     string `json:"name"`
	Value    string `json:"value,omitempty"` // Stored only inside the encrypted document.
	Set      bool   `json:"set,omitempty"`
	Required bool   `json:"required,omitempty"`
	Hint     string `json:"hint,omitempty"`
}

type Package struct {
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Entry   string `json:"entry,omitempty"`
	Origin  string `json:"origin,omitempty"`
	Slot    string `json:"slot,omitempty"`
}

type Server struct {
	ID        string     `json:"id"`
	Key       string     `json:"key"`
	Name      string     `json:"name"`
	Group     string     `json:"group"`
	Favorite  bool       `json:"favorite"`
	Tags      []string   `json:"tags"`
	Transport string     `json:"transport"`
	Command   string     `json:"command"`
	Args      []string   `json:"args"`
	URL       string     `json:"url"`
	Vars      []Variable `json:"vars"`
	Builtin   string     `json:"builtin,omitempty"`
	Package   *Package   `json:"package,omitempty"`
	Origin    string     `json:"origin,omitempty"`
	Review    bool       `json:"review,omitempty"`
	Legacy    bool       `json:"legacy,omitempty"`
}
type Profile struct {
	Saved   []Bookmark `json:"saved,omitempty"`
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	Servers []Server   `json:"servers"`
}
type Snapshot struct {
	ID        string   `json:"id"`
	ProfileID string   `json:"profileId"`
	Name      string   `json:"name"`
	When      int64    `json:"when"`
	Servers   []Server `json:"servers,omitempty"`
}
type Good struct {
	Server Server `json:"server"`
	When   int64  `json:"when"`
}
type Preferences struct {
	Language string `json:"language"`
	Theme    string `json:"theme"`
	Tray     bool   `json:"tray"`
}
type Database struct {
	SavedSearches map[string][]string `json:"savedSearches,omitempty"`
	AssistantKeys map[string]string   `json:"assistantKeys,omitempty"` // profile-scoped, encrypted at rest, never in View or Migration
	Revision      int                 `json:"revision"`
	Active        string              `json:"active"`
	Profiles      []Profile           `json:"profiles"`
	Snapshots     []Snapshot          `json:"snapshots"`
	Verified      map[string][]Good   `json:"verified"`
	Prefs         Preferences         `json:"prefs"`
}

func initial() Database {
	p := Profile{ID: newID(), Name: "Personal", Servers: []Server{BuiltIn("toolbox")}}
	return Database{Active: p.ID, Profiles: []Profile{p, {ID: newID(), Name: "Work", Servers: []Server{}}}, Verified: make(map[string][]Good), Prefs: Preferences{Language: "zh", Theme: "system"}}
}
func (d *Database) active() *Profile {
	for i := range d.Profiles {
		if d.Profiles[i].ID == d.Active {
			return &d.Profiles[i]
		}
	}
	return nil
}
func (p *Profile) server(id string) *Server {
	for i := range p.Servers {
		if p.Servers[i].ID == id {
			return &p.Servers[i]
		}
	}
	return nil
}
func (s Server) display() Server {
	s = clone(s)
	for i, v := range s.Vars {
		s.Vars[i].Set = v.Value != ""
		s.Vars[i].Value = ""
	}
	if s.Args == nil {
		s.Args = []string{}
	}
	if s.Tags == nil {
		s.Tags = []string{}
	}
	if s.Vars == nil {
		s.Vars = []Variable{}
	}
	return s
}
func (s Server) missing() []string {
	var names []string
	for _, v := range s.Vars {
		if v.Required && v.Value == "" {
			names = append(names, v.Name)
		}
	}
	return names
}
func (s Server) signature() string {
	s.Name, s.Key, s.Group, s.Origin = "", "", "", ""
	if len(s.Args) == 0 {
		s.Args = nil
	}
	if len(s.Vars) == 0 {
		s.Vars = nil
	}
	s.Tags = nil
	s.Favorite = false
	s.Review = false
	return digest(encode(s))
}
func (d *Database) markGood(s Server) {
	a := d.Verified[s.ID]
	if len(a) > 0 && a[0].Server.signature() == s.signature() {
		return
	}
	d.Verified[s.ID] = append([]Good{{s, now()}}, a[:min(len(a), 2)]...)
}
func (d *Database) previous(s Server) *Good {
	for _, v := range d.Verified[s.ID] {
		if v.Server.signature() != s.signature() {
			return &v
		}
	}
	return nil
}

var (
	localeRE     = regexp.MustCompile(`^[a-z]{2,3}(?:-[A-Za-z0-9]{2,8}){0,2}$`)
	keyRE        = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)
	idRE         = regexp.MustCompile(`^[a-f0-9]{32}$`)
	envRE        = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]{0,127}$`)
	headerRE     = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9-]{0,95}$`)
	credentialRE = regexp.MustCompile(`(?i)(?:\b(?:sk-[A-Za-z0-9_-]{12,}|gh[pousr]_[A-Za-z0-9_]{10,}|github_pat_[\w-]+|AKIA[A-Z0-9]{16}|xox[baprs]-[\w-]+|eyJ[\w-]{10,}\.[\w-]+\.[\w-]+)|(?:^|[\s./?&_-])(?:api[-_]?key|client[-_]?secret|token|access[-_]?key|password|passwd|secret|authorization|bearer)(?:$|[=: /\t])|://[^/\s@]+@)`)
	unsafeRune   = regexp.MustCompile("[\\x00-\\x1f\\x7f\u202a-\u202e\u2066-\u2069]")
)

func clean(s string, n int) bool {
	return utf8.ValidString(s) && len(s) <= n && !unsafeRune.MatchString(s) && !credentialRE.MatchString(s)
}
func validEndpoint(raw string) bool {
	u, e := url.Parse(raw)
	if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || !clean(raw, 2048) || !clean(u.Path, 2048) {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback())
}
func validate(s Server) error {
	if !idRE.MatchString(s.ID) || !keyRE.MatchString(s.Key) || strings.TrimSpace(s.Name) == "" || len(s.Tags) > 24 || len(s.Args) > 128 || len(s.Vars) > 64 {
		return fail("invalid")
	}
	for _, field := range append([]string{s.Name, s.Group, s.Key}, s.Tags...) {
		if !clean(field, 120) {
			return fail("sensitive")
		}
	}
	if !clean(s.Origin, 320) {
		return fail("invalid")
	}
	switch s.Transport {
	case "stdio":
		if s.URL != "" {
			return fail("invalid")
		}
		if s.Builtin != "" {
			if !slices.Contains([]string{"toolbox", "clock", "text"}, s.Builtin) || s.Command != "" || s.Package != nil || len(s.Args)+len(s.Vars) > 0 {
				return fail("invalid")
			}
		} else if s.Package != nil {
			if s.Command != "" || !s.Package.valid() {
				return fail("package")
			}
		} else if strings.TrimSpace(s.Command) == "" || !clean(s.Command, 1024) {
			return fail("command")
		}
		for _, v := range s.Args {
			if !clean(v, 4096) {
				return fail("sensitive")
			}
		}
	case "http", "sse":
		if !validEndpoint(s.URL) || s.Package != nil || s.Builtin != "" || s.Command != "" || len(s.Args) > 0 {
			return fail("url")
		}
	default:
		return fail("invalid")
	}
	keys := map[string]bool{}
	for _, v := range s.Vars {
		k := strings.ToUpper(v.Name)
		if keys[k] || len(v.Value) > 32768 || strings.ContainsAny(v.Value, "\r\n\x00") || !clean(v.Hint, 256) {
			return fail("variable")
		}
		if s.Transport == "stdio" {
			if !envRE.MatchString(v.Name) {
				return fail("variable")
			}
		} else if !headerRE.MatchString(v.Name) || strings.HasPrefix(k, "MCP-") || slices.Contains([]string{"HOST", "CONTENT-LENGTH", "TRANSFER-ENCODING", "ACCEPT", "CONTENT-TYPE", "CONNECTION", "ORIGIN", "PROXY-AUTHORIZATION"}, k) {
			return fail("variable")
		}
		keys[k] = true
	}
	return nil
}
func mergeVariables(s *Server, old Server) {
	for i, v := range s.Vars {
		if v.Set && v.Value == "" && s.Transport == old.Transport && s.URL == old.URL {
			for _, o := range old.Vars {
				if v.Name == o.Name {
					s.Vars[i].Value = o.Value
				}
			}
		}
		s.Vars[i].Set = false
	}
}

type Event struct {
	Time   int64  `json:"time"`
	ID     string `json:"id"`
	Code   string `json:"code"`
	Level  string `json:"level"`
	Detail string `json:"detail,omitempty"`
	MS     int64  `json:"ms,omitempty"`
}

func platformID() string { return runtime.GOOS + "/" + runtime.GOARCH }
