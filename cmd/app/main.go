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

	appID      = "app.wesync.WeSync"
	hiddenFlag = "--hidden"
)

func main() {
	initAppLog()
	app := NewApp()
	startHidden := slices.Contains(os.Args[1:], hiddenFlag)

	wails := application.New(application.Options{
		Name: "WeSync",
		Icon: iconBytes,
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: appID,
			OnSecondInstanceLaunch: func(launch application.SecondInstanceData) {
				if !slices.Contains(launch.Args, hiddenFlag) {
					app.showWindow()
				}
			},
		},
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
			ApplicationID:                 appID,
			ProgramName:                   appID,
		},
	})

	window := wails.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "WeSync",
		Width:            1100,
		Height:           760,
		MinWidth:         480,
		MinHeight:        480,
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

	wails.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		go fitWindowToScreen(window)
	})

	runTray(wails, app.showWindow, app.quit)

	if err := wails.Run(); err != nil {
		log.Fatalf("app: %v", err)
	}
}
