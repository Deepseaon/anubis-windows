//go:build !windows

package main

import "context"

func serviceInit()                             {}
func registerServiceStop(_ context.CancelFunc) {}
func serviceStopped()                          {}
