package main

import (
	"context"
	"embed"
	"github.com/Iiviavs/budwin/pkg/optimizer"
	"log"
	"os"
	"path/filepath"

	"github.com/Iiviavs/budwin/pkg/tray"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/windows/icon.ico
var iconData []byte

func main() {
	app := NewApp()

	tempIcon := filepath.Join(os.TempDir(), "budwin_tray.ico")
	if len(iconData) > 0 {
		_ = os.WriteFile(tempIcon, iconData, 0644)
	}

	err := wails.Run(&options.App{
		Title:              "budwin",
		SingleInstanceLock: &options.SingleInstanceLock{UniqueId: "9bbf41d1-4459-4dc8-9a01-f5b3dfd166c5"},
		Width:              1060,
		Height:             700,
		MinWidth:           180,
		MinHeight:          32,
		Frameless:          true,
		HideWindowOnClose:  true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 0, G: 0, B: 0, A: 0},
		OnStartup: func(ctx context.Context) {
			app.startup(ctx)
			tray.InitTray(ctx, tempIcon)
		},
		OnShutdown: func(ctx context.Context) {
			if err := optimizer.ShutdownAutoBoost(); err != nil {
				log.Printf("Game Boost restore pending: %v", err)
			}
			tray.RemoveTray()
		},
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: true,
			WindowIsTranslucent:  false,
			BackdropType:         windows.None, // None eliminates the rectangular grey Acrylic/Mica corners!
			Theme:                windows.Dark,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
