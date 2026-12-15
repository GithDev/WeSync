package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoWailsV2OrStandaloneWebview2(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(wd, "..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	for _, mod := range []string{"github.com/wailsapp/wails/v2", "github.com/wailsapp/go-webview2"} {
		if strings.Contains(string(b), mod+" ") {
			t.Errorf("go.mod depends on %s, whose WebView2 resize path calls os.Exit(1) and kills the app", mod)
		}
	}
}
