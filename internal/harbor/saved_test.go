package harbor

import (
	"bytes"
	"slices"
	"testing"
)

func TestPersonalWishlist(t *testing.T) {
	h := mockHome(t)
	initial := h.d.Active
	const name = "io.github.modelcontextprotocol/server-filesystem"
	const source = "official"
	want := []Bookmark{{source, name}}
	for range 2 {
		check(t, h.Bookmark(initial, source, name, true))
	}
	view, e := h.View()
	check(t, e)
	if !slices.Equal(view.Profiles[0].Saved, want) {
		t.Fatal("duplicate or lost wishlist")
	}
	view.Profiles[0].Saved[0].Name = "edited"
	if !slices.Equal(h.d.active().Saved, want) {
		t.Fatal("borrowed writable slice")
	}
	blob, e := h.Export()
	check(t, e)
	if !bytes.Contains(blob, []byte(name)) || bytes.Contains(blob, []byte("https://")) {
		t.Fatal("portable ID")
	}
	check(t, h.Profile(h.d.Profiles[1].ID, ""))
	verifyCode(t, h.Bookmark(initial, source, name, false), "drift")
	view, e = h.View()
	check(t, e)
	for _, p := range view.Profiles {
		if len(p.Saved) > 0 {
			t.Fatal("cross-profile leak")
		}
	}
	_, e = h.Import(blob, true)
	check(t, e)
	if !slices.Equal(h.d.active().Saved, want) {
		t.Fatal("wishlist did not migrate")
	}
	for range 2 {
		check(t, h.Bookmark(h.d.Active, source, name, false))
	}
	if len(h.d.active().Saved) != 0 {
		t.Fatal("item not removed")
	}
	check(t, h.Profile(initial, ""))
	if len(h.d.active().Saved) != 1 {
		t.Fatal("original profile changed")
	}
	verifyCode(t, h.Bookmark(initial, "unknown", name, true), "invalid")
	for _, bad := range []string{"invalid", "https://example.org", "io.github.example/../exec", "example/foo?x=1", "x/foo#bar", "example/sk-personalKeyHere"} {
		verifyCode(t, h.Bookmark(initial, source, bad, true), "invalid")
		_, e = readMigration(bytes.ReplaceAll(blob, []byte(name), []byte(bad)))
		verifyCode(t, e, "format")
	}
	verifyCode(t, checkBookmarks(append(want, want...)), "conflict")
	verifyCode(t, checkBookmarks(make([]Bookmark, 101)), "limit")
}
