//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// configureProcGroup puts the child in its own process group so a signal sent
// to -pid reaches it (and not the controller).
func configureProcGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// gracefulStop sends SIGTERM, which Anubis handles by draining connections.
func gracefulStop(pid int) error {
	return syscall.Kill(pid, syscall.SIGTERM)
}
