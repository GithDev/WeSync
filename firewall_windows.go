//go:build windows

package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
	"wesync/internal/stmanager"
)

var legacyFirewallRules = []string{"WeSync Syncthing Sync"}

type firewallRule struct {
	name string
	args []string
}

func firewallRules(exe string) []firewallRule {
	program := "program=" + exe
	return []firewallRule{
		{"WeSync Peer", []string{program, "protocol=TCP"}},
		{"WeSync Discovery", []string{program, "protocol=UDP"}},
		{"Syncthing Discovery", []string{"protocol=UDP", "localport=21027"}},
		{"WeSync Sync TCP", []string{"protocol=TCP", "localport=22000"}},
		{"WeSync Sync QUIC", []string{"protocol=UDP", "localport=22000"}},
	}
}

func firewallMain(action string) int {
	if logFile, err := openInstallLog(); err == nil {
		log.SetOutput(logFile)
		defer logFile.Close()
	}
	if err := runFirewallCommand(action); err != nil {
		log.Printf("firewall %s failed: %v", action, err)
		return 1
	}
	log.Printf("firewall %s: ok", action)
	if marker, err := firewallOKMarker(); err == nil {
		os.WriteFile(marker, nil, 0o644) //nolint:errcheck
	}
	return 0
}

func firewallOKMarker() (string, error) {
	dir, err := stmanager.ExeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "data", "firewall.ok"), nil
}

func openInstallLog() (*os.File, error) {
	dir, err := stmanager.ExeDir()
	if err != nil {
		return nil, err
	}
	dataDir := filepath.Join(dir, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	return os.OpenFile(filepath.Join(dataDir, "install.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
}

func runFirewallCommand(action string) error {
	if action != "install" && action != "remove" {
		return fmt.Errorf("unknown action %q (want install or remove)", action)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	rules := firewallRules(exe)
	for _, name := range legacyFirewallRules {
		deleteFirewallRule(name)
	}
	for _, rule := range rules {
		deleteFirewallRule(rule.name)
	}
	if action == "remove" {
		return nil
	}
	for _, rule := range rules {
		if err := addFirewallRule(rule); err != nil {
			return err
		}
	}
	return nil
}

func addFirewallRule(rule firewallRule) error {
	args := append([]string{"advfirewall", "firewall", "add", "rule", "name=" + rule.name, "dir=in", "action=allow", "profile=any"}, rule.args...)
	if out, err := netsh(args...).CombinedOutput(); err != nil {
		return fmt.Errorf("add firewall rule %q: %v: %s", rule.name, err, out)
	}
	return nil
}

func deleteFirewallRule(name string) {
	netsh("advfirewall", "firewall", "delete", "rule", "name="+name).Run() //nolint:errcheck
}

func netsh(args ...string) *exec.Cmd {
	systemDir, err := windows.GetSystemDirectory()
	if err != nil {
		systemDir = filepath.Join(os.Getenv("SystemRoot"), "System32")
	}
	cmd := exec.Command(filepath.Join(systemDir, "netsh.exe"), args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	return cmd
}
