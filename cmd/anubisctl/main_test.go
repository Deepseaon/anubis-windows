package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRingBuffer(t *testing.T) {
	r := newRing(3)
	r.add("a")
	r.add("b")
	r.add("c")
	r.add("d")
	got := r.snapshot()
	want := []string{"b", "c", "d"}
	if len(got) != len(want) {
		t.Fatalf("len=%d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got[%d]=%q, want %q", i, got[i], want[i])
		}
	}
}

func TestLocalOnlyMiddleware(t *testing.T) {
	h := localOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, addr := range []string{"127.0.0.1:54321", "[::1]:54321"} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("addr %s got %d, want 200", addr, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "192.168.1.10:54321"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("non-local addr got %d, want 403", rec.Code)
	}
}

func TestHandleEnvReadWriteAndBackup(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte("BIND=:8923\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	c := &controller{
		workDir: dir,
		envPath: envPath,
		logBuf:  newRing(10),
		subs:    map[chan string]struct{}{},
	}

	// GET
	req := httptest.NewRequest(http.MethodGet, "/api/env", nil)
	rec := httptest.NewRecorder()
	c.handleEnv(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/env status=%d", rec.Code)
	}

	// PUT
	body, _ := json.Marshal(map[string]string{"content": "BIND=:8924\nMETRICS_BIND=:9091\n"})
	req = httptest.NewRequest(http.MethodPut, "/api/env", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	c.handleEnv(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/env status=%d", rec.Code)
	}

	bak, err := os.ReadFile(envPath + ".bak")
	if err != nil || string(bak) != "BIND=:8923\n" {
		t.Fatalf("unexpected backup: %q, err=%v", string(bak), err)
	}
	if got := c.metricsURL(); got != "http://127.0.0.1:9091" {
		t.Fatalf("metricsURL=%q, want http://127.0.0.1:9091", got)
	}
}

func TestParsePromMetrics(t *testing.T) {
	sample := `
# HELP anubis_challenges_issued Total challenges issued
anubis_challenges_issued{method="fast"} 12
anubis_challenges_issued{method="wasm"} 3
anubis_challenges_validated{method="fast"} 11
anubis_failed_validations{method="fast"} 2
anubis_proxied_requests_total{host="example.com"} 42
`
	got := parsePromMetrics(sample)
	if got["issued"].(int64) != 15 {
		t.Fatalf("issued=%v, want 15", got["issued"])
	}
	if got["validated"].(int64) != 11 {
		t.Fatalf("validated=%v, want 11", got["validated"])
	}
	if got["failed"].(int64) != 2 {
		t.Fatalf("failed=%v, want 2", got["failed"])
	}
	if got["proxied"].(int64) != 42 {
		t.Fatalf("proxied=%v, want 42", got["proxied"])
	}
}
