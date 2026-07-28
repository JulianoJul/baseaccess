//go:build wails

package main

import (
	"context"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

const WebView2RuntimeDir = "Microsoft.WebView2.FixedVersionRuntime.150.0.4078.105.x64"

func main() {
	app := NewApp()

	handler, err := NewTemplateHandler(app)
	if err != nil {
		log.Fatalf("error creando template handler: %v", err)
	}

	err = wails.Run(&options.App{
		Title:  "Gestión de Expedientes con Historial",
		Width:  980,
		Height: 640,
		AssetServer: &assetserver.Options{
			Handler: handler,
		},
		OnStartup: func(ctx context.Context) {
			app.Startup(ctx)
		},
		OnShutdown: app.Shutdown,
		Bind: []interface{}{
			app,
		},
		EnableDefaultContextMenu: true,
		Debug: options.Debug{
			OpenInspectorOnStartup: false,
		},
		// Solo aplica en Windows (WebView2). En Linux/macOS se ignora.
		Windows: &windows.Options{
			WebviewBrowserPath: WebView2RuntimeDir,
		},
	})
	if err != nil {
		panic(err)
	}
}
