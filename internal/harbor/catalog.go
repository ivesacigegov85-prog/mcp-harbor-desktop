package harbor

import (
	"context"
	"slices"
	"strings"
)

// Public results stay inside their originating profile. The secondary key is a
// digest, so the SQLite key space does not disclose search terms or cursors.
type catalogPage struct {
	Page
	Registry string `json:"registry"`
}

type CatalogCard struct {
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Version     string   `json:"version"`
	Description string   `json:"description"`
	Registry    string   `json:"registry"`
	Source      string   `json:"source"`
	Fetched     int64    `json:"fetched"`
	Formats     []string `json:"formats"`
}

func catalogPrefix(profile string) string {
	return "shelf:" + digest([]byte(profile)) + ":"
}

// Keep newest successful pages first even when a search is repeated. Cache
// failures must not prevent users from seeing freshly downloaded metadata.
func (v *vault) cachePage(prefix, key string, page catalogPage) {
	data := encode(page)
	if len(data) > MaxFile {
		return
	}
	tx, err := v.db.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()
	if _, err = tx.Exec("INSERT OR REPLACE INTO records(k,v) VALUES(?,?)", key, v.seal(key, data)); err != nil {
		return
	}
	for _, bound := range []struct {
		scope string
		limit int
	}{{prefix, 25}, {"shelf:", 64}} {
		if _, err = tx.Exec(`DELETE FROM records WHERE k IN (SELECT k FROM records WHERE k LIKE ? ORDER BY rowid DESC LIMIT -1 OFFSET ?)`, bound.scope+"%", bound.limit); err != nil {
			return
		}
	}
	// Older releases shared this disposable cache across profiles. Never show
	// legacy history under an arbitrary profile when upgrading.
	if _, err = tx.Exec(`DELETE FROM records WHERE k LIKE 'cache:%'`); err != nil {
		return
	}
	_ = tx.Commit()
}

func (h *Hub) clearCatalog(profile string, approved bool) error {
	if !approved {
		return fail("confirm")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.d.Active != profile {
		return fail("drift")
	}
	h.cacheEpoch++
	if _, err := h.v.db.Exec(`DELETE FROM records WHERE k LIKE ?`, catalogPrefix(profile)+"%"); err != nil {
		return fail("storage")
	}
	return nil
}

func shortText(v string, max int) string {
	if len(v) <= max {
		return v
	}
	r := []rune(v)
	if len(r) > max {
		return string(r[:max]) + "…"
	}
	return v
}

// Only return the fields needed for local browsing. In particular, no package
// arguments, URLs, search strings, environment variables or launch commands.
func (h *Hub) catalog(ctx context.Context, profile string) ([]CatalogCard, error) {
	h.mu.Lock()
	active, epoch := h.d.Active, h.cacheEpoch
	h.mu.Unlock()
	if active != profile {
		return nil, fail("drift")
	}
	keys, err := h.v.keys(catalogPrefix(profile))
	if err != nil {
		return nil, err
	}
	seen := map[Bookmark]bool{}
	cards := []CatalogCard{}
	for _, key := range keys {
		if ctx.Err() != nil {
			return nil, fail("cancelled")
		}
		var p catalogPage
		if err := h.v.read(key, &p); err != nil {
			return nil, fail("storage")
		}
		if h.sources[p.Registry] == nil {
			continue
		}
		for _, item := range p.Items {
			id := Bookmark{p.Registry, item.Name}
			if seen[id] || !id.valid() {
				continue
			}
			seen[id] = true
			c := CatalogCard{item.Name, shortText(item.Title, 160), shortText(item.Version, 96), shortText(item.Description, 420), p.Registry, shortText(p.Source, 90), p.Fetched, []string{}}
			add := func(label string) {
				if len(c.Formats) < 8 && clean(label, 32) && strings.TrimSpace(label) != "" && !slices.Contains(c.Formats, label) {
					c.Formats = append(c.Formats, label)
				}
			}
			for _, pkg := range item.Packages {
				add(pkg.Type)
			}
			for _, endpoint := range item.Remotes {
				add(endpoint.Type)
			}
			cards = append(cards, c)
			if len(cards) >= 1000 {
				break
			}
		}
		if len(cards) >= 1000 {
			break
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.d.Active != profile || h.cacheEpoch != epoch {
		return nil, fail("drift")
	}
	return cards, nil
}
