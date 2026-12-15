//go:build !windows

package main

import (
	"fmt"
	"os"
)

func firewallMain(string) int {
	fmt.Fprintln(os.Stderr, "firewall rules are only managed on Windows")
	return 1
}
