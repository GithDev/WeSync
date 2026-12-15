package main

import "github.com/wailsapp/wails/v3/pkg/application"

const screenFillRatio = 0.9

func fitWindowToScreen(window *application.WebviewWindow) {
	screen, err := window.GetScreen()
	if err != nil || screen == nil {
		return
	}
	area := screen.WorkArea
	bounds := window.Bounds()
	if contains(area, bounds) {
		return
	}
	maxWidth := int(float64(area.Width) * screenFillRatio)
	maxHeight := int(float64(area.Height) * screenFillRatio)
	if bounds.Width > area.Width || bounds.Height > area.Height {
		window.SetSize(min(bounds.Width, maxWidth), min(bounds.Height, maxHeight))
	}
	window.Center()
}

func contains(outer, inner application.Rect) bool {
	return inner.X >= outer.X &&
		inner.Y >= outer.Y &&
		inner.X+inner.Width <= outer.X+outer.Width &&
		inner.Y+inner.Height <= outer.Y+outer.Height
}
