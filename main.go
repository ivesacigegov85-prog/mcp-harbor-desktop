//go:build !harness

package main

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"harbor.local/desktop/internal/harbor"
)

//go:embed all:dist
var assets embed.FS

//go:embed assets/harbor.png
var icon []byte

type Bridge struct {
	hub   *harbor.Hub
	app   *application.App
	issue string
}

func (b *Bridge) Invoke(ctx context.Context, action, raw string) harbor.Response {
	if b.hub == nil {
		return harbor.Response{Error: b.issue}
	}
	return b.hub.Dispatch(ctx, action, raw)
}
func (b *Bridge) SaveDocument(kind, content string) string {
	if kind != "profile" && kind != "doctor" || len(content) > harbor.MaxFile {
		return "invalid"
	}
	filename := "harbor-" + kind + ".json"
	path, e := b.app.Dialog.SaveFile().AddFilter("JSON", "*.json").SetFilename(filename).PromptForSingleSelection()
	if path == "" || e != nil {
		return "cancel"
	}
	if !strings.EqualFold(filepath.Ext(path), ".json") {
		path += ".json"
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if os.IsExist(e) {
		return "exists"
	}
	if e != nil {
		return "write"
	}
	_, e = f.WriteString(content)
	if f.Close() != nil || e != nil {
		return "write"
	}
	return "ok"
}
func (b *Bridge) OpenLink(link string) bool {
	u, e := url.Parse(link)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return false
	}
	return b.app.Browser.OpenURL(link) == nil
}
func main() {
	if len(os.Args) == 3 {
		switch os.Args[1] {
		case "--builtin":
			if harbor.RunBuiltIn(os.Args[2]) != nil {
				os.Exit(1)
			}
			return
		case "--launch":
			if harbor.RunLauncher(os.Args[2]) != nil {
				os.Exit(1)
			}
			return
		}
	}
	slog.SetDefault(slog.New(slog.DiscardHandler))
	web, _ := fs.Sub(assets, "dist")
	bridge := &Bridge{}
	var window *application.WebviewWindow
	var quitting atomic.Bool
	show := func() {
		if window != nil {
			window.Show()
			window.Restore()
			window.Focus()
		}
	}
	app := application.New(application.Options{
		Name: harbor.Product, Description: "One place to manage your MCP servers.",
		Services:       []application.Service{application.NewService(bridge)},
		Assets:         application.AssetOptions{Handler: application.BundledAssetFileServer(web), DisableLogging: true},
		Mac:            application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		Logger:         slog.New(slog.DiscardHandler),
		SingleInstance: &application.SingleInstanceOptions{UniqueID: "io.mcpharbor.desktop", OnSecondInstanceLaunch: func(application.SecondInstanceData) { show() }},
		OnShutdown: func() {
			if bridge.hub != nil {
				bridge.hub.Close()
			}
		},
	})
	bridge.app = app
	hub, e := harbor.Open()
	if e != nil {
		bridge.issue = e.Error()
	} else {
		bridge.hub = hub
	}
	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: harbor.Product, URL: "/", Width: 1360, Height: 886, MinWidth: 760, MinHeight: 560,
		BackgroundColour: application.NewRGB(246, 248, 251),
		DevToolsEnabled:  false,
	})
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !quitting.Load() && hub != nil && hub.UseTray() {
			e.Cancel()
			window.Hide()
		}
	})
	app.SetIcon(icon)
	tray := app.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetTooltip(harbor.Product)
	menu := app.NewMenu()
	open, quit := "显示主窗口", "退出"
	if hub != nil && hub.English() {
		open, quit = "Show window", "Quit"
	}
	menu.Add(open).OnClick(func(*application.Context) { show() })
	menu.AddSeparator()
	menu.Add(quit).OnClick(func(*application.Context) { quitting.Store(true); app.Quit() })
	tray.SetMenu(menu)
	tray.OnClick(show)
	if e = app.Run(); e != nil {
		os.Exit(1)
	}
}
