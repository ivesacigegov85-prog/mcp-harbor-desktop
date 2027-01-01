package harbor

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func queued(t *testing.T, h *Hub) prepared {
	t.Helper()
	exe, e := os.Executable()
	check(t, e)
	s := testLocal()
	s.ID = newID()
	s.Command = ""
	s.Package = &Package{Kind: "npm", Name: "harbor-offline-toolbox", Version: "1.0.0", Slot: newID()}
	p := InstallPlan{Token: newID(), Server: s, Folder: s.Package.dir(h.v.path, s.ID), Commands: []Command{{File: exe, Args: []string{"--test-idle", "descendant"}}}}
	job := prepared{p, s, h.d.Active, h.d.Revision, now()}
	h.installs[p.Token] = job
	return job
}

func TestCancelInstallAndShutdown(t *testing.T) {
	for _, shutdown := range []bool{false, true} {
		h := mockHome(t)
		job := queued(t, h)
		verifyCode(t, h.CancelInstall(job.plan.Token), "drift")
		done := make(chan error, 1)
		go func() { _, e := h.Install(t.Context(), job.plan.Token, true); done <- e }()
		deadline := time.Now().Add(10 * time.Second)
		for {
			if _, e := os.Stat(job.plan.Folder); e == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("installer did not start")
			}
			time.Sleep(10 * time.Millisecond)
		}
		if shutdown {
			h.Close()
		} else {
			res := h.Dispatch(t.Context(), "cancelInstall", string(encode(Object{"token": job.plan.Token})))
			if res.Error != "" {
				t.Fatal(res.Error)
			}
		}
		select {
		case e := <-done:
			verifyCode(t, e, "cancelled")
		case <-time.After(8 * time.Second):
			t.Fatal("installer was not terminated")
		}
		if _, e := os.Stat(job.plan.Folder); !os.IsNotExist(e) {
			t.Fatal("partial slot survived cancellation")
		}
		if len(h.busy) > 0 || len(h.cancelInstall) > 0 || h.d.active().server(job.cfg.ID) != nil {
			t.Fatal("busy flag or canceled catalog entry remained")
		}
		verifyCode(t, h.CancelInstall(job.plan.Token), "drift")
	}
}

func TestInstallFolderCollision(t *testing.T) {
	h := mockHome(t)
	job := queued(t, h)
	path := filepath.Join(job.plan.Folder, "keep")
	writeTest(t, path, []byte("preserve"))
	_, e := h.Install(t.Context(), job.plan.Token, true)
	verifyCode(t, e, "storage")
	if !bytes.Equal(testRead(t, path), []byte("preserve")) {
		t.Fatal("unrelated data removed")
	}
}

func TestUpdateScopeAndFailure(t *testing.T) {
	h := mockHome(t)
	var calls atomic.Int64
	routes(t, func(_ *http.Request) (*http.Response, error) {
		calls.Add(1)
		return respond(http.StatusTooManyRequests, "{}")
	})
	cfg := queued(t, h).cfg
	h.d.active().Servers = append(h.d.active().Servers, cfg)
	h.status[cfg.ID] = Status{State: "running", Update: "2.0.0"}
	imported := clone(cfg)
	imported.ID = newID()
	imported.Review = true
	imported.Package.Slot = ""
	h.d.active().Servers = append(h.d.active().Servers, imported)
	errors := h.Updates(t.Context())
	if calls.Load() != 1 || errors[cfg.ID] != "rate" || len(errors) != 1 {
		t.Fatal("unexpected metadata request")
	}
	st := h.status[cfg.ID]
	if st.Update != "" || st.UpdateIssue != "rate" || st.UpdateChecked == 0 || st.State != "running" {
		t.Fatal("stale update or status overwritten")
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	_ = h.Updates(canceled)
	if calls.Load() != 1 {
		t.Fatal("query after cancellation")
	}
}
