//go:build windows

package main

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// configureProcGroup puts the child in a new process group so we can send it a
// CTRL_BREAK event without affecting the controller itself.
func configureProcGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_NEW_PROCESS_GROUP,
	}
}

// gracefulStop asks the child to shut down cleanly. Anubis maps a CTRL_BREAK
// event to os.Interrupt and drains in-flight connections before exiting.
func gracefulStop(pid int) error {
	return windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(pid))
}
