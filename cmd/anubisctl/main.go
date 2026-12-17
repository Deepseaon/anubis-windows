// Command anubisctl is a small local control panel for Anubis on Windows.
//
// It serves a web UI (bound to localhost) that can edit the .env config, start
// /stop/restart the anubis.exe process, stream its logs live, and poll its
// health endpoint. It manages anubis as a child process; no Windows service
// installation is required.
package main

import (
	"bufio"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web/index.html
var webFS embed.FS

var (
	ctlVersion = "dev"

	listenAddr = flag.String("listen", "127.0.0.1:7600", "address for the control panel to listen on (keep it on localhost)")
	anubisPath = flag.String("anubis", "", "path to anubis.exe (default: next to anubisctl)")
	workDir    = flag.String("dir", "", "working directory holding .env (default: the anubis.exe directory)")
	envFile    = flag.String("env", "", "path to .env file to edit (default: <dir>/.env)")
	openFlag   = flag.Bool("open", true, "open the control panel in the default browser on start")
	showVer    = flag.Bool("version", false, "print anubisctl version and exit")
)

func main() {
	flag.Parse()
	if *showVer {
		fmt.Println("anubisctl", ctlVersion)
		return
	}

	exeDir, _ := os.Executable()
	exeDir = filepath.Dir(exeDir)

	ap := *anubisPath
	if ap == "" {
		ap = filepath.Join(exeDir, anubisExeName())
	}
	if _, err := os.Stat(ap); err != nil {
		log.Fatalf("anubis 可执行文件未找到: %s(用 --anubis 指定路径): %v", ap, err)
	}

	wd := *workDir
	if wd == "" {
		wd = filepath.Dir(ap)
	}

	ep := *envFile
	if ep == "" {
		ep = filepath.Join(wd, ".env")
	}

	c := &controller{
		anubisPath: ap,
		workDir:    wd,
		envPath:    ep,
		logBuf:     newRing(2000),
		subs:       map[chan string]struct{}{},
	}
	c.version = c.readVersion()

	mux := http.NewServeMux()
	mux.HandleFunc("/", c.handleIndex)
	mux.HandleFunc("/api/state", c.handleState)
	mux.HandleFunc("/api/start", c.handleStart)
	mux.HandleFunc("/api/stop", c.handleStop)
	mux.HandleFunc("/api/restart", c.handleRestart)
	mux.HandleFunc("/api/env", c.handleEnv)
	mux.HandleFunc("/api/genkey", c.handleGenKey)
	mux.HandleFunc("/api/logs", c.handleLogs)
	mux.HandleFunc("/api/logs/stream", c.handleLogStream)
	mux.HandleFunc("/api/metrics", c.handleMetrics)

	url := "http://" + *listenAddr + "/"
	log.Printf("Anubis 控制器已启动:%s", url)
	log.Printf("管理目标:%s(工作目录 %s)", ap, wd)
	if *openFlag {
		go openBrowser(url)
	}

	srv := &http.Server{Addr: *listenAddr, Handler: localOnly(mux)}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// localOnly rejects requests that aren't from the loopback interface, a basic
// guard since the panel can control a process.
func localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.RemoteAddr
		if i := strings.LastIndex(host, ":"); i >= 0 {
			host = host[:i]
		}
		host = strings.Trim(host, "[]")
		if host != "127.0.0.1" && host != "::1" {
			http.Error(w, "control panel is restricted to localhost", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ----------------------------------------------------------------------------

type controller struct {
	anubisPath string
	workDir    string
	envPath    string
	version    string

	mu        sync.Mutex
	cmd       *exec.Cmd
	startedAt time.Time
	exitErr   string

	logBuf *ring
	subsMu sync.Mutex
	subs   map[chan string]struct{}
}

func (c *controller) metricsURL() string {
	bind := ":9090"
	if env, err := readEnvFile(c.envPath); err == nil {
		if v, ok := env["METRICS_BIND"]; ok && strings.TrimSpace(v) != "" {
			bind = v
		}
	}
	if strings.HasPrefix(bind, ":") {
		bind = "127.0.0.1" + bind
	}
	return "http://" + bind
}

func (c *controller) running() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cmd != nil
}

// ----- process control ------------------------------------------------------

func (c *controller) start() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cmd != nil {
		return fmt.Errorf("anubis 已在运行")
	}

	cmd := exec.Command(c.anubisPath)
	cmd.Dir = c.workDir
	configureProcGroup(cmd)

	// Anubis logs to stderr (slog) and may print to stdout; merge both into a
	// single pipe so we capture everything in order.
	pr, pw, err := os.Pipe()
	if err != nil {
		return err
	}
	cmd.Stdout = pw
	cmd.Stderr = pw

	if err := cmd.Start(); err != nil {
		pr.Close()
		pw.Close()
		return err
	}
	pw.Close() // the child holds its own copy; close ours so EOF works
	c.cmd = cmd
	c.startedAt = time.Now()
	c.exitErr = ""
	c.appendLog(fmt.Sprintf("=== anubis started (pid %d) ===", cmd.Process.Pid))

	go c.pump(pr)

	go func() {
		err := cmd.Wait()
		c.mu.Lock()
		c.cmd = nil
		if err != nil {
			c.exitErr = err.Error()
		}
		c.mu.Unlock()
		c.appendLog("=== anubis stopped ===")
	}()

	return nil
}

func (c *controller) stop() error {
	c.mu.Lock()
	cmd := c.cmd
	c.mu.Unlock()
	if cmd == nil {
		return fmt.Errorf("anubis 未在运行")
	}

	pid := cmd.Process.Pid
	c.appendLog("=== requesting graceful shutdown ===")
	_ = gracefulStop(pid)

	// wait up to 8s, then force kill
	deadline := time.After(8 * time.Second)
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-deadline:
			c.appendLog("=== graceful shutdown timed out, forcing kill ===")
			_ = cmd.Process.Kill()
			return nil
		case <-tick.C:
			if !c.running() {
				return nil
			}
		}
	}
}

func (c *controller) pump(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		c.appendLog(sc.Text())
	}
}

// ----- logs -----------------------------------------------------------------

func (c *controller) appendLog(line string) {
	stamped := line
	c.logBuf.add(stamped)
	c.subsMu.Lock()
	for ch := range c.subs {
		select {
		case ch <- stamped:
		default:
		}
	}
	c.subsMu.Unlock()
}

func (c *controller) subscribe() chan string {
	ch := make(chan string, 256)
	c.subsMu.Lock()
	c.subs[ch] = struct{}{}
	c.subsMu.Unlock()
	return ch
}

func (c *controller) unsubscribe(ch chan string) {
	c.subsMu.Lock()
	delete(c.subs, ch)
	c.subsMu.Unlock()
}

// ----- helpers --------------------------------------------------------------

func (c *controller) readVersion() string {
	out, err := exec.Command(c.anubisPath, "--version").Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}

func (c *controller) health() string {
	if !c.running() {
		return "stopped"
	}
	client := http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Get(c.metricsURL() + "/healthz")
	if err != nil {
		return "starting"
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return "healthy"
	}
	return "unhealthy"
}

// ----- HTTP handlers --------------------------------------------------------

func (c *controller) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, _ := webFS.ReadFile("web/index.html")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

func (c *controller) handleState(w http.ResponseWriter, r *http.Request) {
	c.mu.Lock()
	running := c.cmd != nil
	var pid int
	var uptime float64
	if running {
		pid = c.cmd.Process.Pid
		uptime = time.Since(c.startedAt).Seconds()
	}
	exitErr := c.exitErr
	c.mu.Unlock()

	writeJSON(w, map[string]any{
		"running":    running,
		"pid":        pid,
		"uptime":     int(uptime),
		"health":     c.health(),
		"version":    c.version,
		"ctlVersion": ctlVersion,
		"anubisPath": c.anubisPath,
		"workDir":    c.workDir,
		"envPath":    c.envPath,
		"metricsURL": c.metricsURL(),
		"exitErr":    exitErr,
	})
}

func (c *controller) handleStart(w http.ResponseWriter, r *http.Request) {
	if err := c.start(); err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (c *controller) handleStop(w http.ResponseWriter, r *http.Request) {
	if err := c.stop(); err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (c *controller) handleRestart(w http.ResponseWriter, r *http.Request) {
	if c.running() {
		if err := c.stop(); err != nil {
			httpErr(w, err)
			return
		}
	}
	// brief settle so the listener is released before rebind
	time.Sleep(400 * time.Millisecond)
	if err := c.start(); err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (c *controller) handleEnv(w http.ResponseWriter, r *http.Request) {
	envPath := c.envPath
	switch r.Method {
	case http.MethodGet:
		data, err := os.ReadFile(envPath)
		if err != nil {
			data = []byte("")
		}
		writeJSON(w, map[string]any{"content": string(data), "path": envPath})
	case http.MethodPut, http.MethodPost:
		var body struct {
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			httpErr(w, err)
			return
		}
		// keep a .bak of the previous version
		if old, err := os.ReadFile(envPath); err == nil {
			_ = os.WriteFile(envPath+".bak", old, 0o644)
		}
		if err := os.WriteFile(envPath, []byte(body.Content), 0o644); err != nil {
			httpErr(w, err)
			return
		}
		writeJSON(w, map[string]any{"ok": true, "path": envPath})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *controller) handleGenKey(w http.ResponseWriter, r *http.Request) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		httpErr(w, err)
		return
	}
	writeJSON(w, map[string]any{"key": hex.EncodeToString(b)})
}

func (c *controller) handleLogs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"lines": c.logBuf.snapshot()})
}

func (c *controller) handleMetrics(w http.ResponseWriter, r *http.Request) {
	url := c.metricsURL() + "/metrics"
	if !c.running() {
		writeJSON(w, map[string]any{"available": false, "url": url})
		return
	}
	client := http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Get(url)
	if err != nil {
		writeJSON(w, map[string]any{"available": false, "url": url})
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		writeJSON(w, map[string]any{"available": false, "url": url})
		return
	}
	stats := parsePromMetrics(string(body))
	stats["available"] = true
	stats["url"] = url
	writeJSON(w, stats)
}

// parsePromMetrics extracts key Anubis counters from Prometheus exposition text.
func parsePromMetrics(text string) map[string]any {
	var issued, validated, failed, proxied float64
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := fields[0]
		if idx := strings.IndexByte(name, '{'); idx >= 0 {
			name = name[:idx]
		}
		val, err := strconv.ParseFloat(fields[len(fields)-1], 64)
		if err != nil {
			continue
		}
		switch name {
		case "anubis_challenges_issued":
			issued += val
		case "anubis_challenges_validated":
			validated += val
		case "anubis_failed_validations":
			failed += val
		case "anubis_proxied_requests_total":
			proxied += val
		}
	}
	return map[string]any{
		"issued":    int64(issued),
		"validated": int64(validated),
		"failed":    int64(failed),
		"proxied":   int64(proxied),
	}
}

func (c *controller) handleLogStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := c.subscribe()
	defer c.unsubscribe(ch)

	// send backlog first
	for _, line := range c.logBuf.snapshot() {
		fmt.Fprintf(w, "data: %s\n\n", sseEscape(line))
	}
	flusher.Flush()

	ctx := r.Context()
	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case line := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", sseEscape(line))
			flusher.Flush()
		case <-keepalive.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

// ----- small utils ----------------------------------------------------------

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func httpErr(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
}

func sseEscape(s string) string {
	// SSE data lines can't contain raw newlines; ours are single lines already.
	return strings.ReplaceAll(s, "\n", " ")
}

func anubisExeName() string {
	if isWindows() {
		return "anubis.exe"
	}
	return "anubis"
}

func openBrowser(url string) {
	time.Sleep(300 * time.Millisecond)
	var cmd *exec.Cmd
	switch {
	case isWindows():
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

// readEnvFile parses a .env style file into a map (KEY=VALUE, # comments).
func readEnvFile(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if i := strings.Index(line, "="); i > 0 {
			m[strings.TrimSpace(line[:i])] = strings.TrimSpace(line[i+1:])
		}
	}
	return m, nil
}
