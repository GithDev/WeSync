package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	coldStartTimeout    = 30 * time.Second
	lateStartTimeout    = 10 * time.Minute
	backendPollInterval = 500 * time.Millisecond
)

type App struct {
	wails  *application.App
	window *application.WebviewWindow

	quitRequested atomic.Bool
	startupErr    atomic.Pointer[string]
}

func NewApp() *App { return &App{} }

func (a *App) ServiceStartup(_ context.Context, _ application.ServiceOptions) error {
	go a.startBackend()
	return nil
}

func (a *App) startBackend() {
	log.Printf("app: checking backend on :%d", backendPort)

	if isBackendReady() {
		log.Printf("app: backend already running")
		a.loadUIFromBackend()
		return
	}

	exe, _ := os.Executable()
	svcExe := filepath.Join(filepath.Dir(exe), svcBinaryName())
	log.Printf("app: backend not ready, starting %s", svcExe)

	if _, err := os.Stat(svcExe); err != nil {
		log.Printf("app: ERROR — %s not found: %v", svcExe, err)
		a.failStartup("WeSync's background service is missing from the installation.")
		return
	}

	cmd := exec.Command(svcExe)
	if err := cmd.Start(); err != nil {
		log.Printf("app: ERROR starting backend: %v", err)
		a.failStartup("WeSync's background service could not be started.")
		return
	}
	log.Printf("app: backend started (pid %d)", cmd.Process.Pid)
	exited := make(chan struct{})
	go func() {
		cmd.Wait() //nolint:errcheck
		close(exited)
	}()

	if !waitForBackend(coldStartTimeout, exited) {
		log.Printf("app: ERROR — backend did not respond within %s", coldStartTimeout)
		a.failStartup("WeSync's background service did not start in time.")
		if !waitForBackend(lateStartTimeout, exited) {
			return
		}
		log.Printf("app: backend came up late — recovering")
		a.startupErr.Store(nil)
	}

	log.Printf("app: backend ready")
	a.loadUIFromBackend()
}

func waitForBackend(timeout time.Duration, exited <-chan struct{}) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if isBackendReady() {
			return true
		}
		select {
		case <-exited:
			return isBackendReady()
		case <-time.After(backendPollInterval):
		}
	}
	return isBackendReady()
}

func (a *App) loadUIFromBackend() {
	if runtime.GOOS == "linux" {
		a.window.SetURL(backendURL)
	}
}

func (a *App) failStartup(msg string) {
	a.startupErr.Store(&msg)
	a.window.Show()
}

func (a *App) startupError() (string, bool) {
	if p := a.startupErr.Load(); p != nil {
		return *p, true
	}
	return "", false
}

func (a *App) hideToTrayInsteadOfClosing() bool {
	if a.quitRequested.Load() {
		return false
	}
	go a.notifyActive(false)
	a.window.Hide()
	return true
}

func (a *App) notifyActive(active bool) {
	body, _ := json.Marshal(map[string]bool{"active": active})
	req, err := http.NewRequest(http.MethodPut, backendURL+"/api/active", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("app: notifyActive(%v): %v", active, err)
		return
	}
	resp.Body.Close()
}

func (a *App) PickFolder() string {
	if a.wails == nil {
		return ""
	}
	dir, err := a.wails.Dialog.OpenFile().
		SetTitle("Select folder to share via WeSync").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		AttachToWindow(a.window).
		PromptForSingleSelection()
	if err != nil {
		log.Printf("app: folder picker closed without a selection: %v", err)
		return ""
	}
	return dir
}

func (a *App) showWindow() {
	if a.window == nil {
		return
	}
	a.window.Show()
	go a.notifyActive(true)
}

func (a *App) quit() {
	a.quitRequested.Store(true)
	if a.wails != nil {
		a.wails.Quit()
	}
}

func isBackendReady() bool {
	conn, err := net.DialTimeout("tcp", backendAddr, time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func svcBinaryName() string {
	if runtime.GOOS == "windows" {
		return "wesync.exe"
	}
	return "wesync"
}
