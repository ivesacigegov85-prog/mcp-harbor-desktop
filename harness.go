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
	dir, e := os.MkdirTemp("", "harbor-e2e-")
	if e != nil {
		panic(e)
	}
	defer os.RemoveAll(dir)
	hub, e := harbor.Isolated(dir)
	if e != nil {
		panic(e)
	}
	defer hub.Close()
	token := rand.Text()
	addr := "127.0.0.1:39194"
	assets, _ := fs.Sub(web, "build/renderer-test")
	server := http.FileServerFS(assets)
	index, _ := fs.ReadFile(assets, "index.html")
	index = bytes.Replace(index, []byte("<head>"), []byte(`<head><meta name="harbor-harness" content="`+token+`">`), 1)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr {
			http.Error(w, "Host", 403)
			return
		}
		if r.URL.Path == "/__testRPC" {
			if r.Header.Get("X-Harbor-Test") != token || r.Method != "POST" || r.Header.Get("Origin") != "http://"+addr {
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
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(index)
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
