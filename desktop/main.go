//go:build !web

// Window version (Wails): the one used on Windows and as the Mac app.
// The server version for the browser is in web.go (go build -tags web).
package main

import (
	"context"
	"embed"
	goruntime "runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"FinanceTracker/app"
)

//go:embed all:frontend/dist
var assets embed.FS

// App: the methods of app.App, exposed to the frontend as window.go.main.App.*
type App struct{ *app.App }

// window implements app.UI with the native functions of Wails.
type window struct{ ctx context.Context }

func (w *window) ChooseFolder(title, initial string) (string, error) {
	return runtime.OpenDirectoryDialog(w.ctx, runtime.OpenDialogOptions{Title: title, DefaultDirectory: initial})
}

func (w *window) Emit(event string, data any) {
	if w.ctx != nil {
		runtime.EventsEmit(w.ctx, event, data)
	}
}

func (w *window) Quit() {
	if w.ctx != nil {
		runtime.Quit(w.ctx)
	}
}

func main() {
	app.Mode = "window"
	ui := &window{}
	a := app.New(ui)
	// on Mac the standard menus are needed: without "Edit" ⌘C / ⌘V do not work in the fields
	var bar *menu.Menu
	if goruntime.GOOS == "darwin" {
		bar = menu.NewMenu()
		bar.Append(menu.AppMenu())
		bar.Append(menu.EditMenu())
		bar.Append(menu.WindowMenu())
	}
	err := wails.Run(&options.App{
		Title:            "FinanceTracker",
		Width:            1360,
		Height:           860,
		MinWidth:         1100,
		MinHeight:        640,
		Menu:             bar,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 246, G: 246, B: 243, A: 1},
		OnStartup:        func(ctx context.Context) { ui.ctx = ctx; app.Start(a) },
		OnShutdown:       func(context.Context) { app.Close(a) },
		Bind:             []interface{}{&App{a}},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
