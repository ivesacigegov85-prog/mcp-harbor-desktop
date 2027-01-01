//go:build harness

// An isolated, loopback-only test host. Excluded from all desktop packages.
package main

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/json"
	"fmt"
	"harbor.local/desktop/internal/harbor"
	"io"
	"io/fs"
	"net/http"
	"os"
	"sync"
	"time"
)

//go:embed all:build/renderer-test
var web embed.FS

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--builtin" {
		if harbor.RunBuiltIn(os.Args[2]) != nil {
			os.Exit(1)
		}
		return
	}
	// Each Playwright test gets a fresh browser context. Keep its private
	// catalog across reloads and retire it before the next context starts.
	// This test host is intentionally single-worker.
	var mu sync.RWMutex
	var hub *harbor.Hub
	var dir, token, session string
	closeHome := func() {
		if hub != nil {
			hub.Close()
			hub = nil
			_ = os.RemoveAll(dir)
		}
	}
	defer closeHome()
	addr := "127.0.0.1:39194"
	assets, _ := fs.Sub(web, "build/renderer-test")
	server := http.FileServerFS(assets)
	index, _ := fs.ReadFile(assets, "index.html")

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr {
			http.Error(w, "Host", 403)
			return
		}
		cookie, _ := r.Cookie("harbor-test-home")
		if r.URL.Path == "/__testRPC" {
			mu.RLock()
			defer mu.RUnlock()
			if hub == nil || cookie == nil || cookie.Value != session || r.Header.Get("X-Harbor-Test") != token || r.Method != "POST" || r.Header.Get("Origin") != "http://"+addr {
				http.Error(w, "Forbidden", 403)
				return
			}
			var query struct {
				Action string
				Args   json.RawMessage
			}
			if json.NewDecoder(io.LimitReader(r.Body, 2*harbor.MaxFile)).Decode(&query) != nil {
				http.Error(w, "Invalid", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(hub.Dispatch(r.Context(), query.Action, string(query.Args)))
			return
		}
		if r.URL.Path == "/" {
			// A readiness probe is not a new browser context. In particular,
			// probing a busy port must never replace the active test's home.
			if r.Header.Get("Sec-Fetch-Dest") != "document" {
				w.WriteHeader(http.StatusOK)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if cookie == nil || cookie.Value != session || hub == nil {
				closeHome()
				fresh, err := os.MkdirTemp("", "harbor-e2e-")
				if err != nil {
					http.Error(w, "Temporary directory", 500)
					return
				}
				next, err := harbor.Isolated(fresh)
				if err != nil {
					_ = os.RemoveAll(fresh)
					http.Error(w, "Isolated catalog", 500)
					return
				}
				hub, dir, token, session = next, fresh, rand.Text(), rand.Text()
				http.SetCookie(w, &http.Cookie{Name: "harbor-test-home", Value: session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(bytes.Replace(index, []byte("<head>"), []byte(`<head><meta name="harbor-harness" content="`+token+`">`), 1))
			return
		}
		server.ServeHTTP(w, r)
	})
	fmt.Println("Isolated UI tests at http://" + addr)
	srv := http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 4 * time.Second}
	if srv.ListenAndServe() != nil {
		os.Exit(1)
	}
}
