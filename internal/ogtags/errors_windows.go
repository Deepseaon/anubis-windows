//go:build windows

package ogtags

import (
	"errors"
	"syscall"

	"golang.org/x/sys/windows"
)

// Winsock reports refused connections as WSAECONNREFUSED (10061), which does
// not match syscall.ECONNREFUSED via errors.Is on Windows.
func isConnRefused(err error) bool {
	return errors.Is(err, windows.WSAECONNREFUSED) || errors.Is(err, syscall.ECONNREFUSED)
}
