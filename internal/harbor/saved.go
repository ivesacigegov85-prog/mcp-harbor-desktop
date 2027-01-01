package harbor

import (
	"regexp"
	"slices"
	"strings"
)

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
