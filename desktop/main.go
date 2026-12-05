//go:build !web

// Versione con finestra (Wails): quella che usi su Windows.
// La versione server per il browser è in web.go (go build -tags web).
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

// App: i metodi di app.App, esposti al frontend come window.go.main.App.*
type App struct{ *app.App }

// finestra implementa app.Interfaccia con le funzioni native di Wails.
type finestra struct{ ctx context.Context }

func (f *finestra) ScegliCartella(titolo, iniziale string) (string, error) {
	return runtime.OpenDirectoryDialog(f.ctx, runtime.OpenDialogOptions{Title: titolo, DefaultDirectory: iniziale})
}

func (f *finestra) Emetti(evento string, dati any) {
	if f.ctx != nil {
		runtime.EventsEmit(f.ctx, evento, dati)
	}
}

func (f *finestra) Esci() {
	if f.ctx != nil {
		runtime.Quit(f.ctx)
	}
}

func main() {
	app.Modo = "finestra"
	ui := &finestra{}
	a := app.Nuova(ui)
	// su Mac servono i menu standard: senza «Modifica» non funzionano ⌘C / ⌘V nei campi
	var barra *menu.Menu
	if goruntime.GOOS == "darwin" {
		barra = menu.NewMenu()
		barra.Append(menu.AppMenu())
		barra.Append(menu.EditMenu())
		barra.Append(menu.WindowMenu())
	}
	err := wails.Run(&options.App{
		Title:            "FinanceTracker",
		Width:            1360,
		Height:           860,
		MinWidth:         1100,
		MinHeight:        640,
		Menu:             barra,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 246, G: 246, B: 243, A: 1},
		OnStartup:        func(ctx context.Context) { ui.ctx = ctx; app.Avvia(a) },
		OnShutdown:       func(context.Context) { app.Chiudi(a) },
		Bind:             []interface{}{&App{a}},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
