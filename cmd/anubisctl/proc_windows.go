//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

const (
	createNewProcessGroup = 0x00000200
	ctrlBreakEvent        = 1
)

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	generateConsoleCtrlEvent = kernel32.NewProc("GenerateConsoleCtrlEvent")
)

// configureProcGroup puts the child in a new process group so we can send it a
// CTRL_BREAK event without affecting the controller itself.
func configureProcGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: createNewProcessGroup,
	}
}

// gracefulStop asks the child to shut down cleanly. Anubis maps a CTRL_BREAK
// event to os.Interrupt and drains in-flight connections before exiting.
func gracefulStop(pid int) error {
	r1, _, err := generateConsoleCtrlEvent.Call(uintptr(ctrlBreakEvent), uintptr(uint32(pid)))
	if r1 == 0 {
		return err
	}
	return nil
}
