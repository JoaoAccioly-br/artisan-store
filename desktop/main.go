package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"github.com/joao-accioly/artisan-store/desktop/internal/keyring"
	"github.com/joao-accioly/artisan-store/desktop/internal/notifier"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app, err := NewApp(
		keyring.NewOSStore(keyring.DefaultServiceName),
		notifier.NewOSNotifier(),
	)
	if err != nil {
		log.Fatalf("erro ao inicializar aplicação desktop: %v", err)
	}

	if err := wails.Run(&options.App{
		Title:     "Artisan Store — Gestão da Doceria",
		Width:     1360,
		Height:    860,
		MinWidth:  1024,
		MinHeight: 700,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 253, G: 248, B: 242, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
	}); err != nil {
		log.Fatalf("erro ao executar janela Wails: %v", err)
	}
}
