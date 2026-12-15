package main

import (
	"log"
	"os"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	backendPort = 47820
	backendAddr = "localhost:47820"
	backendURL  = "http://localhost:47820"

	linuxDesktopFileID = "app.wesync.WeSync"
)

func main() {
	initAppLog()
	app := NewApp()
	startHidden := slices.Contains(os.Args[1:], "--hidden")

	wails := application.New(application.Options{
		Name: "WeSync",
		Icon: iconBytes,
		Assets: application.AssetOptions{
			Handler: newProxy(app, backendURL),
		},
		Services: []application.Service{
			application.NewService(app),
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true,
			ApplicationID:                 linuxDesktopFileID,
			ProgramName:                   linuxDesktopFileID,
		},
	})

	window := wails.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "WeSync",
		Width:            1100,
		Height:           760,
		MinWidth:         480,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(248, 250, 252),
		Hidden:           startHidden,
	})

	app.wails = wails
	app.window = window

	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if app.hideToTrayInsteadOfClosing() {
			e.Cancel()
		}
	})

	runTray(wails, app.showWindow, app.quit)

	if err := wails.Run(); err != nil {
		log.Fatalf("app: %v", err)
	}
}
