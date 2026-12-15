//go:build windows

package stmanager

import (
	"errors"
	"log"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const processExitWaitMs = 5000

func killByPath(exePath string) {
	target := filepath.Clean(exePath)
	pids, err := processIDsByImage(filepath.Base(target))
	if err != nil {
		log.Printf("stmanager: killByPath(%s): %v", exePath, err)
		return
	}
	for _, pid := range pids {
		if terminateIfPath(pid, target) {
			log.Printf("stmanager: killed stale Syncthing at %s (pid %d)", exePath, pid)
		}
	}
}

func processIDsByImage(image string) ([]uint32, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snapshot) //nolint:errcheck

	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	var pids []uint32
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), image) {
			pids = append(pids, entry.ProcessID)
		}
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return nil, err
	}
	return pids, nil
}

func terminateIfPath(pid uint32, target string) bool {
	access := uint32(windows.PROCESS_QUERY_LIMITED_INFORMATION | windows.PROCESS_TERMINATE | windows.SYNCHRONIZE)
	process, err := windows.OpenProcess(access, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(process) //nolint:errcheck

	buf := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(process, 0, &buf[0], &size); err != nil {
		return false
	}
	if !strings.EqualFold(filepath.Clean(windows.UTF16ToString(buf[:size])), target) {
		return false
	}
	if err := windows.TerminateProcess(process, 1); err != nil {
		log.Printf("stmanager: terminate pid %d: %v", pid, err)
		return false
	}
	windows.WaitForSingleObject(process, processExitWaitMs) //nolint:errcheck
	return true
}

func killSyncthingByHome(_ string) int { return 0 }
