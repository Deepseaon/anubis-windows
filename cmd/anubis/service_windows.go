//go:build windows

package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows/svc"
)

const serviceName = "anubis"

var (
	runningAsService bool
	svcCancelCh      = make(chan context.CancelFunc, 1)
	svcDone          = make(chan struct{})
	svcRunExited     = make(chan struct{})
)

// serviceInit detects whether the process was started by the Windows Service
// Control Manager. If so it switches the working directory from System32 to
// the directory containing the executable, redirects logging to a file
// (services have no console), and starts the SCM control handler.
func serviceInit() {
	isSvc, err := svc.IsWindowsService()
	if err != nil || !isSvc {
		return
	}
	runningAsService = true

	if exe, err := os.Executable(); err == nil {
		_ = os.Chdir(filepath.Dir(exe))
	}

	logPath := os.Getenv("ANUBIS_LOG_FILE")
	if logPath == "" {
		logPath = "anubis.log"
	}
	if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
		os.Stderr = f
		os.Stdout = f
		log.SetOutput(f)
	}

	go func() {
		defer close(svcRunExited)
		if err := svc.Run(serviceName, &windowsService{}); err != nil {
			log.Printf("windows service control handler failed: %v", err)
		}
	}()
}

// registerServiceStop hands the main context's cancel function to the SCM
// control handler so that a service Stop request shuts Anubis down the same
// way SIGTERM does elsewhere.
func registerServiceStop(cancel context.CancelFunc) {
	if !runningAsService {
		return
	}
	svcCancelCh <- cancel
}

// serviceStopped signals the SCM control handler that main has finished and
// waits for it to report the final Stopped state before the process exits.
func serviceStopped() {
	if !runningAsService {
		return
	}
	close(svcDone)
	select {
	case <-svcRunExited:
	case <-time.After(5 * time.Second):
	}
}

type windowsService struct{}

func (ws *windowsService) Execute(args []string, r <-chan svc.ChangeRequest, status chan<- svc.Status) (svcSpecificEC bool, exitCode uint32) {
	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}

	var cancel context.CancelFunc
	for {
		select {
		case c := <-r:
			switch c.Cmd {
			case svc.Interrogate:
				status <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending, WaitHint: uint32((15 * time.Second).Milliseconds())}
				if cancel == nil {
					select {
					case cancel = <-svcCancelCh:
					case <-time.After(5 * time.Second):
					}
				}
				if cancel != nil {
					cancel()
				}
				select {
				case <-svcDone:
				case <-time.After(15 * time.Second):
				}
				return false, 0
			}
		case cancel = <-svcCancelCh:
			// hold on to the cancel function as soon as main provides it
		case <-svcDone:
			// main returned on its own
			return false, 0
		}
	}
}
