//go:build linux

package api

import (
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	folderPickTitle   = "Select folder to share via WeSync"
	portalPickTimeout = 5 * time.Minute

	portalResponseSuccess   uint32 = 0
	portalResponseCancelled uint32 = 1
)

var errPortalUnavailable = errors.New("file chooser portal unavailable")

func pickFolder() (string, error) {
	path, err := pickFolderPortal()
	if !errors.Is(err, errPortalUnavailable) {
		return path, err
	}
	if path, ok := pickFolderDialog(); ok {
		return path, nil
	}
	return "", err
}

func pickFolderDialog() (string, bool) {
	for _, args := range [][]string{
		{"zenity", "--file-selection", "--directory", "--title=" + folderPickTitle},
		{"kdialog", "--getexistingdirectory", "/", "--title", folderPickTitle},
	} {
		out, err := exec.Command(args[0], args[1:]...).Output()
		if err == nil {
			return strings.TrimSpace(string(out)), true
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return "", true
		}
	}
	return "", false
}

func pickFolderPortal() (string, error) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return "", fmt.Errorf("%w: no session bus: %v", errPortalUnavailable, err)
	}

	token := fmt.Sprintf("wesync%d", time.Now().UnixNano())
	sender := strings.ReplaceAll(strings.TrimPrefix(conn.Names()[0], ":"), ".", "_")
	reqPath := dbus.ObjectPath("/org/freedesktop/portal/desktop/request/" + sender + "/" + token)

	match := []dbus.MatchOption{
		dbus.WithMatchObjectPath(reqPath),
		dbus.WithMatchInterface("org.freedesktop.portal.Request"),
		dbus.WithMatchMember("Response"),
	}
	if err := conn.AddMatchSignal(match...); err != nil {
		return "", fmt.Errorf("%w: subscribe: %v", errPortalUnavailable, err)
	}
	defer conn.RemoveMatchSignal(match...) //nolint:errcheck

	sigCh := make(chan *dbus.Signal, 1)
	conn.Signal(sigCh)
	defer conn.RemoveSignal(sigCh)

	obj := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
	opts := map[string]dbus.Variant{
		"handle_token": dbus.MakeVariant(token),
		"directory":    dbus.MakeVariant(true),
		"modal":        dbus.MakeVariant(true),
	}
	if call := obj.Call("org.freedesktop.portal.FileChooser.OpenFile", 0, "", folderPickTitle, opts); call.Err != nil {
		return "", fmt.Errorf("%w: %v", errPortalUnavailable, call.Err)
	}

	timeout := time.After(portalPickTimeout)
	for {
		select {
		case sig := <-sigCh:
			if sig.Path != reqPath || len(sig.Body) < 2 {
				continue
			}
			return portalResponsePath(sig.Body)
		case <-timeout:
			return "", errors.New("folder picker: portal timed out")
		}
	}
}

func portalResponsePath(body []any) (string, error) {
	switch code, _ := body[0].(uint32); code {
	case portalResponseSuccess:
	case portalResponseCancelled:
		return "", nil
	default:
		return "", fmt.Errorf("%w: response code %d", errPortalUnavailable, code)
	}
	results, _ := body[1].(map[string]dbus.Variant)
	uris, _ := results["uris"].Value().([]string)
	if len(uris) == 0 {
		return "", nil
	}
	u, err := url.Parse(uris[0])
	if err != nil {
		return "", fmt.Errorf("folder picker: bad uri %q: %w", uris[0], err)
	}
	return u.Path, nil
}
