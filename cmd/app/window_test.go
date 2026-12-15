package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestContains(t *testing.T) {
	area := application.Rect{X: 0, Y: 0, Width: 1093, Height: 580}
	tests := []struct {
		name   string
		window application.Rect
		want   bool
	}{
		{"fits", application.Rect{X: 10, Y: 10, Width: 800, Height: 500}, true},
		{"exactly fills", area, true},
		{"too tall", application.Rect{X: 0, Y: 0, Width: 800, Height: 760}, false},
		{"too wide", application.Rect{X: 0, Y: 0, Width: 1100, Height: 500}, false},
		{"off the top", application.Rect{X: 10, Y: -90, Width: 800, Height: 500}, false},
		{"off the right", application.Rect{X: 400, Y: 10, Width: 800, Height: 500}, false},
	}
	for _, tt := range tests {
		if got := contains(area, tt.window); got != tt.want {
			t.Errorf("%s: contains = %v, want %v", tt.name, got, tt.want)
		}
	}
}
