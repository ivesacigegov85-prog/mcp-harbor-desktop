package harbor

import (
	"regexp"
	"slices"
	"strings"
)

// Explicit searches are private to the active profile. They never leave the
// local vault in migrations or trigger a background query.
func (h *Hub) savedSearch(id, input string, save bool) error {
	q := strings.TrimSpace(input)
	if !clean(q, 200) || !safeSearch.MatchString(q) {
		return fail("invalid")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.d.Active != id {
		return fail("drift")
	}
	if save && h.d.includesProtected(q) {
		return fail("sensitive")
	}
	searches := h.d.SavedSearches[id]
	pos := slices.IndexFunc(searches, func(v string) bool { return strings.EqualFold(q, v) })
	if (pos >= 0) == save {
		return nil
	}
	next := clone(h.d)
	if next.SavedSearches == nil {
		next.SavedSearches = map[string][]string{}
	}
	if save {
		if len(searches) >= 20 {
			return fail("limit")
		}
		next.SavedSearches[id] = append([]string{q}, searches...)
	} else {
		next.SavedSearches[id] = slices.Delete(next.SavedSearches[id], pos, pos+1)
	}
	return h.commit(next)
}

// A bookmark only identifies a listing. Commands, credentials, metadata and
// URLs never travel with a saved item. Resolving it always takes a user action.
type Bookmark struct {
	Source string `json:"source"`
	Name   string `json:"name"`
}

var listingID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9][A-Za-z0-9_.-]*$`)

func (b Bookmark) valid() bool {
	return clean(b.Source, 64) && keyRE.MatchString(b.Source) && clean(b.Name, 200) && listingID.MatchString(b.Name) && !strings.Contains(b.Name, "..")
}

func checkBookmarks(items []Bookmark) error {
	if len(items) > 100 {
		return fail("limit")
	}
	seen := map[Bookmark]bool{}
	for _, b := range items {
		if !b.valid() {
			return fail("format")
		}
		if seen[b] {
			return fail("conflict")
		}
		seen[b] = true
	}
	return nil
}

func (h *Hub) Bookmark(profile, source, name string, save bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	item := Bookmark{source, name}
	if !item.valid() || save && h.sources[source] == nil {
		return fail("invalid")
	}
	if h.d.Active != profile {
		return fail("drift")
	}
	list := h.d.active().Saved
	i := slices.Index(list, item)
	if (i >= 0) == save {
		return nil
	}
	next := clone(h.d)
	p := next.active()
	if save {
		if len(p.Saved) >= 100 {
			return fail("limit")
		}
		p.Saved = append([]Bookmark{item}, p.Saved...)
	} else {
		p.Saved = slices.Delete(p.Saved, i, i+1)
	}
	return h.commit(next)
}
