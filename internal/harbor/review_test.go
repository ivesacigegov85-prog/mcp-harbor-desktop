package harbor

import "testing"

func TestSnapshotReviewRevision(t *testing.T) {
	h := mockHome(t)
	ctx := testContext(t)
	check(t, h.Snapshot("stable"))
	first := h.d.Snapshots[0].ID
	add := func(kind string) {
		v := BuiltIn(kind)
		v.ID = ""
		_, e := h.Save(v, true)
		check(t, e)
	}
	add("clock")
	state, e := h.View()
	check(t, e)
	r := Request{ID: first, Revision: &state.Revision}
	apply := func(want string) []Change {
		t.Helper()
		reply := h.Dispatch(ctx, "restoreSnapshot", string(encode(r)))
		if reply.Error != want {
			t.Fatalf("expected %q got %q", want, reply.Error)
		}
		if want != "" {
			return nil
		}
		return reply.Value.([]Change)
	}
	if len(apply("")) != 1 {
		t.Fatal("preview missed change")
	}
	add("text")
	r.Confirmed = true
	apply("drift")
	if len(h.d.active().Servers) != 3 {
		t.Fatal("applied unreviewed change")
	}
	r.Revision = nil
	apply("drift")
	state, e = h.View()
	check(t, e)
	r.Revision = &state.Revision
	r.Confirmed = false
	if len(apply("")) != 2 {
		t.Fatal("new preview incomplete")
	}
	check(t, h.ChangePrefs(Preferences{"zh", "dark", false}))
	r.Confirmed = true
	if len(apply("")) != 2 || len(h.d.active().Servers) != 1 {
		t.Fatal("restore failed")
	}
	apply("drift")
	if h.d.Snapshots[0].Name != "Before restore" || len(h.d.Snapshots[0].Servers) != 3 {
		t.Fatal("missing undo snapshot")
	}
}

func TestDoctorExactScope(t *testing.T) {
	h := mockHome(t)
	ctx := testContext(t)
	s, e := h.Save(testRemote(), true)
	check(t, e)
	id := h.d.active().Servers[0].ID
	state, e := h.View()
	check(t, e)
	r := Request{Confirmed: true, IDs: []string{id}, Revision: &state.Revision}
	call := func() Response { return h.Dispatch(ctx, "doctor", string(encode(r))) }
	// A theme write racing the start of a diagnosis must not invalidate it.
	check(t, h.ChangePrefs(Preferences{"en", "dark", false}))
	reply := call()
	if reply.Error != "" {
		t.Fatal(reply.Error)
	}
	rows := reply.Value.(Report).Results
	if len(rows) != 1 || rows[0].ID != id || rows[0].Problem != "" || !rows[0].HasTools {
		t.Fatal("wrong server checked", rows)
	}
	if _, ok := h.status[s.ID]; ok {
		t.Fatal("unselected server touched")
	}
	edit := state.Servers[0]
	edit.Name = "Changed after review"
	_, e = h.Save(edit, true)
	check(t, e)
	if call().Error != "drift" {
		t.Fatal("stale approval accepted")
	}
	r.IDs = []string{newID()}
	r.Revision = nil
	if call().Error != "drift" {
		t.Fatal("missing target expanded to profile")
	}
	r.IDs = []string{s.ID}
	reply = call()
	if reply.Error != "" {
		t.Fatal(reply.Error)
	}
	rows = reply.Value.(Report).Results
	if len(rows) != 1 || rows[0].Problem != "confirm" {
		t.Fatal("unapproved launch", rows)
	}
}
