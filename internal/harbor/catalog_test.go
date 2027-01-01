package harbor

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type testCatalog func(context.Context, string, string) (Page, error)

func (f testCatalog) Search(ctx context.Context, q, c string) (Page, error) { return f(ctx, q, c) }

func TestCatalogIsolationAndDeletion(t *testing.T) {
	dir, ks := t.TempDir(), testStore{}
	h, e := newHub(dir, ks, nil)
	check(t, e)
	defer func() { h.Close() }()
	ctx := testContext(t)
	profile, other := h.d.Active, h.d.Profiles[1].ID
	words, payload := "private-query-"+newID(), "hidden-"+newID()
	check(t, h.v.save("cache:legacy", Page{}))
	calls := 0
	source := testCatalog(func(_ context.Context, q, _ string) (Page, error) {
		calls++
		return Page{Items: []Listing{{Name: "org.example/demo", Title: "工具", Version: fmt.Sprint(calls), Description: strings.Repeat("文", 450), Packages: []Artifact{{Type: "npm", Args: []Field{{Value: payload}}}, {Type: "npm"}}, Remotes: []Remote{{Type: "sse", URL: "https://example.org/" + payload}}}}, Source: "Public", Fetched: now(), Link: "https://example.org/" + q}, nil
	})
	h.sources["official"] = source
	for _, q := range []string{words, words + "2", words} {
		_, e = h.Search(ctx, "official", q, "", false)
		check(t, e)
	}
	check(t, h.Bookmark(profile, "official", "org.example/demo", true))
	check(t, h.savedSearch(profile, "favorite", true))
	h.Close()
	raw, e := os.ReadFile(filepath.Join(dir, "harbor.db"))
	check(t, e)
	for _, v := range []string{words, payload, "org.example/demo"} {
		if bytes.Contains(raw, []byte(v)) {
			t.Fatal("plaintext in SQLite")
		}
	}
	h, e = newHub(dir, ks, nil)
	check(t, e)
	h.sources["official"] = testCatalog(func(context.Context, string, string) (Page, error) { return Page{}, fail("network") })
	rows, e := h.catalog(ctx, profile)
	check(t, e)
	if len(rows) != 1 || rows[0].Version != "3" || !slices.Equal(rows[0].Formats, []string{"npm", "sse"}) || len([]rune(rows[0].Description)) != 421 || bytes.Contains(encode(rows), []byte(payload)) || bytes.Contains(encode(rows), []byte(words)) {
		t.Fatal("wrong card or non-display data exposed")
	}
	legacy, e := h.v.keys("cache:")
	check(t, e)
	if len(legacy) != 0 {
		t.Fatal("unscoped cache retained")
	}
	page, e := h.Search(ctx, "official", words, "", false)
	check(t, e)
	if !page.Cached {
		t.Fatal("cache miss")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, e = h.catalog(cancelled, profile)
	verifyCode(t, e, "cancelled")
	check(t, h.Profile(other, ""))
	_, e = h.catalog(ctx, profile)
	verifyCode(t, e, "drift")
	_, e = h.Search(ctx, "official", words, "", false)
	verifyCode(t, e, "network")
	rows, e = h.catalog(ctx, other)
	check(t, e)
	if len(rows) != 0 {
		t.Fatal("profile contamination")
	}
	verifyCode(t, h.clearCatalog(profile, true), "drift")
	check(t, h.Profile(profile, ""))
	verifyCode(t, h.clearCatalog(profile, false), "confirm")
	data, e := h.Export()
	check(t, e)
	if bytes.Contains(data, []byte(words)) || bytes.Contains(data, []byte(payload)) {
		t.Fatal("cache exported")
	}
	request := string(encode(Request{ID: profile, Confirmed: true}))
	if v := h.Dispatch(ctx, "clearCatalog", request); v.Error != "" {
		t.Fatal(v.Error)
	}
	if v := h.Dispatch(ctx, "catalog", request); v.Error != "" || len(v.Value.([]CatalogCard)) != 0 {
		t.Fatal("clear failed")
	}
	if len(h.d.active().Saved) != 1 || len(h.d.SavedSearches[profile]) != 1 {
		t.Fatal("lost explicit preferences")
	}
	_, e = h.Search(ctx, "official", words, "", false)
	verifyCode(t, e, "network")
}

func TestCatalogRetentionAndStaleResponses(t *testing.T) {
	h := mockHome(t)
	ctx := testContext(t)
	profile := h.d.Active
	h.sources["official"] = testCatalog(func(_ context.Context, q, _ string) (Page, error) {
		return Page{Items: []Listing{{Name: "org.test/" + q}, {Name: "invalid"}}, Source: "Public", Fetched: now()}, nil
	})
	for i := range 27 {
		_, e := h.Search(ctx, "official", fmt.Sprint(i), "", false)
		check(t, e)
	}
	rows, e := h.catalog(ctx, profile)
	check(t, e)
	if len(rows) != 25 || rows[0].Name != "org.test/26" || rows[24].Name != "org.test/2" {
		t.Fatal("wrong retention")
	}
	h.sources["official"] = testCatalog(func(_ context.Context, q, _ string) (Page, error) {
		check(t, h.clearCatalog(profile, true))
		return Page{Items: []Listing{{Name: "org.test/late"}}}, nil
	})
	_, e = h.Search(ctx, "official", "late", "", false)
	verifyCode(t, e, "drift")
	rows, e = h.catalog(ctx, profile)
	check(t, e)
	if len(rows) != 0 {
		t.Fatal("late write after explicit clear")
	}
}
