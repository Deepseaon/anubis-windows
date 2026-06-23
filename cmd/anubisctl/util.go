package main

import (
	"runtime"
	"sync"
)

func isWindows() bool { return runtime.GOOS == "windows" }

// ring is a fixed-size circular buffer of recent log lines, safe for
// concurrent use.
type ring struct {
	mu   sync.Mutex
	buf  []string
	max  int
	head int
	n    int
}

func newRing(max int) *ring {
	return &ring{buf: make([]string, max), max: max}
}

func (r *ring) add(s string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf[r.head] = s
	r.head = (r.head + 1) % r.max
	if r.n < r.max {
		r.n++
	}
}

func (r *ring) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, r.n)
	start := (r.head - r.n + r.max) % r.max
	for i := 0; i < r.n; i++ {
		out = append(out, r.buf[(start+i)%r.max])
	}
	return out
}
