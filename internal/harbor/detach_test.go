package harbor

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
)

func TestDetachAndRestore(t *testing.T) {
	for i, c := range mockHome(t).clients {
		for _, present := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", c.ID, present), func(t *testing.T) {
				h := mockHome(t)
				a := h.clients[i]
				if present {
					src := []byte(fmt.Sprintf(`{"keep":18446744073709551618,"%s":{"user":{"command":"other"}}}`, a.Root))
					if a.Format == "toml" {
						src = []byte("# note\r\n[mcp_servers.user]\r\ncommand = 'other'\r\n")
					}
					if a.Format == "jsonc" {
						src = []byte("{\r\n // keep\r\n \"servers\": {\"user\": {\"command\":\"other\"},},\r\n}")
					}
					writeTest(t, a.Path, append(bytes.Clone(bom), src...))
				}
				saved, e := h.Save(testLocal(), true)
				check(t, e)
				ids := []string{saved.ID, h.d.active().Servers[0].ID}
				plan, e := h.Sync(ids, []string{a.ID}, "")
				check(t, e)
				if !plan.Ready {
					t.Fatal(plan.Changes)
				}
				_, e = h.Sync(ids, []string{a.ID}, plan.Token)
				check(t, e)
				synced := testRead(t, a.Path)
				// Simulate a client writing a separate setting after our update.
				raw := bytes.Replace(synced, []byte("{"), []byte(`{"outside":"sensitive value",`), 1)
				if a.Format == "toml" {
					raw = append(bytes.Clone(synced), []byte("\n[preferences]\nlabel = 'sensitive value'\n")...)
				}
				writeTest(t, a.Path, raw)
				backups, e := h.Backups()
				check(t, e)
				if len(backups) != 1 || !backups[0].Changed || bytes.Contains(encode(backups), []byte("sensitive value")) {
					t.Fatal("unprotected backup")
				}
				id := backups[0].ID
				verifyCode(t, h.Restore(id, true), "drift")
				preview, e := h.Detach(id, "")
				check(t, e)
				if len(preview.Keys) != 2 || !slices.Contains(preview.Keys, saved.Key) || !bytes.Equal(testRead(t, a.Path), raw) {
					t.Fatal("invalid review")
				}
				changed := append(bytes.Clone(raw), ' ')
				writeTest(t, a.Path, changed)
				_, e = h.Detach(id, preview.Token)
				verifyCode(t, e, "drift")
				if !bytes.Equal(testRead(t, a.Path), changed) {
					t.Fatal("external change lost")
				}
				altered := bytes.Replace(raw, []byte("node"), []byte("changed"), 1)
				writeTest(t, a.Path, altered)
				_, e = h.Detach(id, "")
				verifyCode(t, e, "drift")
				writeTest(t, a.Path, []byte("{"))
				_, e = h.Detach(id, "")
				verifyCode(t, e, "format")
				writeTest(t, a.Path, raw)
				_, e = h.Detach(id, preview.Token)
				check(t, e)
				live := testRead(t, a.Path)
				if !bytes.Contains(live, []byte("sensitive value")) || bytes.Contains(live, []byte(saved.Key)) || present && (!bytes.HasPrefix(live, bom) || !bytes.Contains(live, []byte("other"))) {
					t.Fatal("wrong edit range")
				}
				if present && a.Format == "jsonc" && !bytes.Contains(live, []byte("// keep")) {
					t.Fatal("comment lost")
				}
				backups, e = h.Backups()
				check(t, e)
				if len(backups) != 1 || !backups[0].Removal || backups[0].Changed || bytes.Contains(encode(backups), []byte("sensitive value")) {
					t.Fatal("invalid reverse backup")
				}
				_, e = h.Detach(id, "")
				verifyCode(t, e, "noBackup")
				_, e = h.Detach(backups[0].ID, "")
				verifyCode(t, e, "noBackup")
				check(t, h.Restore(backups[0].ID, true))
				if !bytes.Equal(testRead(t, a.Path), raw) {
					t.Fatal("restored bytes differ")
				}
			})
		}
	}
}

func TestCutJSONC(t *testing.T) {
	a := Adapter{Root: "servers", Format: "jsonc"}
	for _, tc := range []struct{ input, want string }{
		{`{"servers":{ "x":{} /*,note*/, "y":{}, "z":{}, }}`, `{"servers":{  /*,note*/ "y":{} , }}`},
		{`{"servers":{"x":{},"z":{},/*keep,*/}}`, `{"servers":{/*keep,*/}}`},
		{`{"servers":{"y":{},"x":{},"z":{}}}`, `{"servers":{"y":{}}}`},
		{`{"servers":{"x":{},"y":{},"z":{},"w":{}}}`, `{"servers":{"y":{},"w":{}}}`},
	} {
		next, e := a.cutJSON([]byte(tc.input), Object{"x": true, "z": true})
		check(t, e)
		if string(next) != tc.want {
			t.Errorf("%q want %q", next, tc.want)
		}
	}
	_, e := a.cutJSON([]byte(`{"servers":{"x":{/*owned comment*/}}}`), Object{"x": true})
	verifyCode(t, e, "drift")
}

func TestOpenedOnce(t *testing.T) {
	h := mockHome(t)
	for range 2 {
		r := h.Dispatch(t.Context(), "opened", "{}")
		if r.Error != "" {
			t.Fatal(r.Error)
		}
	}
	events, e := h.v.events(3)
	check(t, e)
	if len(events) != 1 || events[0].Code != "opened" {
		t.Fatal("startup logged incorrectly")
	}
}
