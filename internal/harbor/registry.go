package harbor

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const officialURL = "https://registry.modelcontextprotocol.io/v0.1/servers"

type Field struct {
	Name        string `json:"name"`
	Hint        string `json:"valueHint"`
	Description string `json:"description"`
	Required    bool   `json:"isRequired"`
	Secret      bool   `json:"isSecret"`
	Value       string `json:"value"`
	Type        string `json:"type"`
}
type Remote struct {
	Type    string  `json:"type"`
	URL     string  `json:"url"`
	Headers []Field `json:"headers"`
}
type Artifact struct {
	Type       string  `json:"registryType"`
	Base       string  `json:"registryBaseUrl"`
	Identifier string  `json:"identifier"`
	Version    string  `json:"version"`
	Transport  Remote  `json:"transport"`
	Env        []Field `json:"environmentVariables"`
	Args       []Field `json:"packageArguments"`
	Runtime    []Field `json:"runtimeArguments"`
}
type Listing struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Repository  struct {
		URL string `json:"url"`
	} `json:"repository"`
	Packages []Artifact `json:"packages"`
	Remotes  []Remote   `json:"remotes"`
	Stars    *int       `json:"stars,omitempty"`
	License  string     `json:"license,omitempty"`
}
type Page struct {
	Items   []Listing `json:"items"`
	Cursor  string    `json:"cursor"`
	Source  string    `json:"source"`
	Link    string    `json:"link"`
	Cached  bool      `json:"cached"`
	Fetched int64     `json:"fetched"`
}
type Registry interface {
	Search(context.Context, string, string) (Page, error)
}
type Official struct{ HTTP *http.Client }

func publicClient() *http.Client {
	return &http.Client{Timeout: 14 * time.Second, CheckRedirect: noRedirect}
}
func fetchJSON(ctx context.Context, cli *http.Client, addr string, out any) error {
	req, e := http.NewRequestWithContext(ctx, "GET", addr, nil)
	if e != nil {
		return fail("url")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "MCP-Harbor-Desktop/"+Version)
	resp, e := cli.Do(req)
	if e != nil {
		return fail("network")
	}
	defer resp.Body.Close()
	if resp.StatusCode == 429 || resp.StatusCode == 403 {
		return fail("rate")
	}
	if resp.StatusCode != 200 {
		return fail("upstream")
	}
	data, e := io.ReadAll(io.LimitReader(resp.Body, MaxFile+1))
	if e != nil || len(data) > MaxFile || json.Unmarshal(data, out) != nil {
		return fail("format")
	}
	return nil
}
func (o Official) Search(ctx context.Context, q, cursor string) (Page, error) {
	var wire struct {
		Servers []struct {
			Data Listing `json:"server"`
			Meta struct {
				Official struct {
					Status string `json:"status"`
					Latest bool   `json:"isLatest"`
				} `json:"io.modelcontextprotocol.registry/official"`
			} `json:"_meta"`
		} `json:"servers"`
		Meta struct {
			Cursor string `json:"nextCursor"`
		} `json:"metadata"`
	}
	params := url.Values{"version": {"latest"}, "limit": {"40"}}
	if q != "" {
		params.Set("search", q)
	}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	addr := officialURL + "?" + params.Encode()
	if e := fetchJSON(ctx, o.HTTP, addr, &wire); e != nil {
		return Page{}, e
	}
	page := Page{Link: addr, Source: "MCP Registry", Items: []Listing{}, Cursor: wire.Meta.Cursor, Fetched: now()}
	seen := map[string]bool{}
	for _, item := range wire.Servers {
		v := item.Data
		if !item.Meta.Official.Latest || item.Meta.Official.Status != "active" || !clean(v.Name, 300) || v.Name == "" || seen[v.Name] {
			continue
		}
		v.Stars = nil
		v.License = ""
		if !validEndpoint(v.Repository.URL) || !strings.HasPrefix(v.Repository.URL, "https://") {
			v.Repository.URL = ""
		}
		seen[v.Name] = true
		page.Items = append(page.Items, v)
	}
	return page, nil
}

var repoRE = regexp.MustCompile(`^https://github\.com/([a-zA-Z0-9_-]+/[a-zA-Z0-9_.-]+)/?$`)

func enrich(ctx context.Context, cli *http.Client, v *Listing) {
	m := repoRE.FindStringSubmatch(v.Repository.URL)
	if m == nil || strings.Contains(m[1], "..") {
		return
	}
	var repo struct {
		Stars   *int `json:"stargazers_count"`
		License struct {
			ID string `json:"spdx_id"`
		} `json:"license"`
	}
	if fetchJSON(ctx, cli, "https://api.github.com/repos/"+strings.TrimSuffix(m[1], ".git"), &repo) != nil {
		return
	}
	v.Stars = repo.Stars
	if repo.License.ID != "NOASSERTION" && clean(repo.License.ID, 80) {
		v.License = repo.License.ID
	}
}

// The popular tab ranks a bounded, disclosed sample by live repository stars.
// Directory sort order and missing counts are never used as a popularity signal.
func popular(ctx context.Context, r Registry) (Page, error) {
	names := []string{"io.github.modelcontextprotocol/server-filesystem", "io.github.microsoft/playwright-mcp", "io.github.upstash/context7", "io.github.github/github-mcp-server", "io.github.ChromeDevTools/chrome-devtools-mcp", "io.github.browserbase/mcp-server-browserbase", "io.github.redis/mcp-redis", "io.github.tavily-ai/tavily-mcp"}
	result := Page{Source: "MCP Registry + GitHub", Link: officialURL, Fetched: now(), Items: []Listing{}}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, name := range names {
		wg.Go(func() {
			page, e := r.Search(ctx, name, "")
			if e != nil {
				return
			}
			for _, v := range page.Items {
				if v.Name != name {
					continue
				}
				enrich(ctx, publicClient(), &v)
				if v.Stars != nil {
					mu.Lock()
					result.Items = append(result.Items, v)
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	slices.SortFunc(result.Items, func(a, b Listing) int { return *b.Stars - *a.Stars })
	if len(result.Items) == 0 {
		return Page{}, fail("noRank")
	}
	return result, nil
}
func (h *Hub) Search(ctx context.Context, source, q, cursor string, ranked bool) (Page, error) {
	r, ok := h.sources[source]
	if !ok || !clean(q, 200) || len(cursor) > 2048 {
		return Page{}, fail("invalid")
	}
	h.mu.Lock()
	if h.d.includesProtected(q, cursor) {
		h.mu.Unlock()
		return Page{}, fail("sensitive")
	}
	profile, epoch := h.d.Active, h.cacheEpoch
	h.mu.Unlock()
	prefix := catalogPrefix(profile)
	key := prefix + digest(encode([]any{source, q, cursor, ranked}))
	var page Page
	var err error
	if ranked {
		page, err = popular(ctx, r)
	} else {
		page, err = r.Search(ctx, q, cursor)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if profile != h.d.Active || epoch != h.cacheEpoch {
		return Page{}, fail("drift")
	}
	if err != nil {
		var saved catalogPage
		if h.v.read(key, &saved) == nil && saved.Registry == source {
			page = saved.Page
			for i := range page.Items {
				scrubListing(&page.Items[i])
			}
			page.Cached = true
			return page, nil
		}
		return Page{}, err
	}
	for i := range page.Items {
		scrubListing(&page.Items[i])
	}
	h.v.cachePage(prefix, key, catalogPage{Page: page, Registry: source})
	return page, nil
}
