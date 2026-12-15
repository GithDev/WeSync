package main

import "github.com/wailsapp/wails/v3/pkg/application"

func runTray(app *application.App, onShow, onQuit func()) {
	tray := app.SystemTray.New()
	if len(iconBytes) > 0 {
		tray.SetIcon(iconBytes)
	}
	tray.SetLabel("WeSync")
	tray.SetTooltip("WeSync — syncing files")

	menu := application.NewMenu()
	menu.Add("Open WeSync").OnClick(func(*application.Context) { onShow() })
	menu.AddSeparator()
	menu.Add("Quit WeSync").OnClick(func(*application.Context) { onQuit() })
	tray.SetMenu(menu)

	tray.OnClick(func() { go onShow() })
}
