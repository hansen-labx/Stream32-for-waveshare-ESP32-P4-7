// Stream32 configuration service.
//
// This is a single-file executable that replaces the old Electron shell.
//
// It does three things:
//   1. Serves the configuration page (desktop/src/renderer) over HTTP,
//      listening on loopback only.
//   2. Exposes the native capabilities that page needs (read/write config,
//      run key actions, enumerate serial ports, login item, tray menu)
//      as HTTP endpoints.
//   3. Puts an icon in the system tray; double-click opens the page.
//
// Why the rewrite: the Electron runtime alone was 168 MB, while the config
// page is just a web page. The Go build is ~14 MB and the same source
// compiles for Windows, macOS and Linux.
//
// Serial ports do not go through this process. The browser speaks Web Serial
// natively, so the page talks to the board directly; no drivers or permission
// handling needed here.
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	appName    = "Stream32"
	appVersion = "2.0.1"

	// Ports start at 17650 and walk upward. A fixed starting point keeps
	// browser bookmarks and the single-instance probe stable.
	preferredPort = 17650
	portAttempts  = 12
)

// The configuration page is embedded at build time, so the executable needs
// no companion files at runtime.
//
//go:embed all:web
var embeddedWeb embed.FS

//go:embed icon.ico
var embeddedIcon []byte

// server holds runtime state.
type server struct {
	baseURL string
	port    int
	web     fs.FS
	store   *Store
	logger  *log.Logger
	mu      sync.Mutex

	// events pushes asynchronous notifications to the page (serial port
	// lists, focus changes, update status). The page used to get these over
	// Electron IPC; Server-Sent Events replaces that.
	events *eventHub

	// serial coordinates the "pick a port" round trip with the page.
	serial *serialBridge

	// link owns the serial port for the whole process lifetime. The page no
	// longer speaks Web Serial directly: closing the configuration page used to
	// drop the connection and leave the board's keys dead.
	link *serialLink
}

func main() {
	var (
		showVersion   = flag.Bool("version", false, "print version and exit")
		noBrowser     = flag.Bool("no-browser", false, "do not open the config page on start")
		fromAutostart = flag.Bool("autostart", false, "started by the login item")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("%s %s (%s/%s)\n", appName, appVersion, runtime.GOOS, runtime.GOARCH)
		return
	}

	// The Windows tray library writes its icon to os.TempDir(). On locked-down
	// machines %TEMP% can be non-writable, which makes SetIcon fail and kills
	// the tray before the app is usable. Check it and fall back to a folder
	// next to the executable - the same place config lives.
	ensureWritableTemp()

	logger, closeLog := newLogger()
	defer closeLog()

	// If an instance is already running, surfacing its page is enough.
	if existing, ok := findRunningInstance(); ok {
		openBrowser(existing)
		return
	}

	store, err := NewStore()

	if err != nil {
		fatal(logger, "cannot initialise config directory: %v", err)
		return
	}

	webFS, err := fs.Sub(embeddedWeb, "web")

	if err != nil {
		fatal(logger, "embedded config page is damaged: %v", err)
		return
	}

	srv := &server{
		store:  store,
		web:    webFS,
		logger: logger,
		events: newEventHub(),
		serial: newSerialBridge(),
	}

	// The resident link needs the event hub, so it is wired after the struct.
	srv.link = newSerialLink(logger, srv.events)
	setActionStore(store)
	setSerialTargetLink(srv.link)
	logSerialSummary(logger)

	// Reconnect the board without waiting for the page: the whole point of the
	// resident link is that keys work with the configuration page closed.
	go srv.autoConnectSerial()

	if err := srv.listen(); err != nil {
		fatal(logger, "cannot start local service: %v", err)
		return
	}

	logger.Printf("config page: %s", srv.baseURL)

	// Opening the browser runs in the background so the HTTP service is
	// usable immediately.
	go func() {
		// Skip the browser when started by the login item, so signing in
		// does not steal focus every time.
		if !*noBrowser && !*fromAutostart {
			time.Sleep(300 * time.Millisecond)
			openBrowser(srv.baseURL)
		}
	}()

	runTray(srv)
}

func fatal(logger *log.Logger, format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	logger.Printf("error: %s", message)
	notifyError(appName, message)
}

// listen walks the port range until one binds.
func (s *server) listen() error {
	for attempt := 0; attempt < portAttempts; attempt++ {
		port := preferredPort + attempt
		address := fmt.Sprintf("127.0.0.1:%d", port)

		listener, err := net.Listen("tcp", address)

		if err != nil {
			continue
		}

		s.port = port
		s.baseURL = "http://" + address + "/"

		mux := http.NewServeMux()
		mux.HandleFunc("/api/", s.handleAPI)
		mux.HandleFunc("/events", s.handleEvents)
		// 托盘「选择串口」打开这一页：端口在不同机器上名字不同，
		// 让用户自己指认最通用。
		mux.HandleFunc("/port-picker", s.handlePortPicker)
		mux.HandleFunc("/port-picker/connect", s.handlePortPickerConnect)
		mux.HandleFunc("/", s.handleStatic)

		go func() {
			httpServer := &http.Server{
				Handler:           mux,
				ReadHeaderTimeout: 15 * time.Second,
			}

			if err := httpServer.Serve(listener); err != nil && err != http.ErrServerClosed {
				s.logger.Printf("service stopped: %v", err)
			}
		}()

		return nil
	}

	return fmt.Errorf("ports %d-%d are all in use", preferredPort, preferredPort+portAttempts-1)
}

// findRunningInstance probes for an existing instance by attempting a TCP
// connection: a reachable port means something is already listening.
func findRunningInstance() (string, bool) {
	for attempt := 0; attempt < portAttempts; attempt++ {
		port := preferredPort + attempt
		address := fmt.Sprintf("127.0.0.1:%d", port)

		conn, err := net.DialTimeout("tcp", address, 200*time.Millisecond)

		if err == nil {
			conn.Close()
			return "http://" + address + "/", true
		}
	}

	return "", false
}

// ── static files ────────────────────────────────────────────────────────────

func (s *server) handleStatic(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/")

	if path == "" {
		path = "index.html"
	}

	file, err := s.web.Open(path)

	if err != nil {
		http.NotFound(w, r)
		return
	}

	defer file.Close()

	info, err := file.Stat()

	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	// The config page changes often; no-cache avoids showing a stale build.
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", contentType(path))

	if seeker, ok := file.(io.ReadSeeker); ok {
		http.ServeContent(w, r, path, info.ModTime(), seeker)
		return
	}

	io.Copy(w, file)
}

func contentType(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "application/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".ico":
		return "image/x-icon"
	case ".woff2":
		return "font/woff2"
	case ".woff":
		return "font/woff"
	default:
		return "application/octet-stream"
	}
}

// ── API ─────────────────────────────────────────────────────────────────────

type apiResponse struct {
	OK    bool   `json:"ok"`
	Value any    `json:"value,omitempty"`
	Error string `json:"error,omitempty"`
}

func (s *server) handleAPI(w http.ResponseWriter, r *http.Request) {
	method := strings.TrimPrefix(r.URL.Path, "/api/")

	if r.Method != http.MethodPost {
		writeJSON(w, apiResponse{OK: false, Error: "only POST is accepted"})
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 32<<20))

	if err != nil {
		writeJSON(w, apiResponse{OK: false, Error: err.Error()})
		return
	}

	var args []any

	if len(body) > 0 {
		// A malformed argument list should not take the request down;
		// fall back to no arguments and let the handler decide.
		_ = json.Unmarshal(body, &args)
	}

	value, err := s.dispatch(method, args)

	if err != nil {
		// Business errors return 200 so the page can read the message.
		s.logger.Printf("%s failed: %v", method, err)
		writeJSON(w, apiResponse{OK: false, Error: err.Error()})
		return
	}

	writeJSON(w, apiResponse{OK: true, Value: value})
}

// writeJSON marshals to memory first, then sends the body with an explicit
// Content-Length.
//
// Do not use json.NewEncoder(w).Encode() here: for responses above a few KB
// Go switches to chunked transfer encoding, and clients that read until the
// connection closes end up with the chunk boundary appended to the JSON
// (visible as a trailing hex fragment such as "50f9"). Declaring the length
// sidesteps the whole issue.
func writeJSON(w http.ResponseWriter, payload apiResponse) {
	encoded, err := json.Marshal(payload)

	if err != nil {
		encoded = []byte(`{"ok":false,"error":"failed to serialise response"}`)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(encoded)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(encoded)
}

// ── helpers ─────────────────────────────────────────────────────────────────

func openBrowser(url string) {
	var candidates [][]string

	switch runtime.GOOS {
	case "windows":
		// rundll32 url.dll,FileProtocolHandler is flaky in some environments
		// (service sessions, restricted shells). Try real browsers first,
		// then fall back to the shell association.
		candidates = [][]string{
			{"cmd", "/c", "start", "", url},
			{"rundll32", "url.dll,FileProtocolHandler", url},
		}
	case "darwin":
		candidates = [][]string{{"open", url}}
	default:
		candidates = [][]string{{"xdg-open", url}}
	}

	for _, candidate := range candidates {
		// No HideWindow here: that field only exists on Windows, and this
		// file is shared by all platforms. A brief console flash at startup
		// is preferable to losing cross-platform compilation.
		command := exec.Command(candidate[0], candidate[1:]...)

		if err := command.Start(); err == nil {
			// Reap the child in the background so it does not linger as a zombie.
			go command.Wait()
			return
		}
	}

	// Nothing worked: leave the address in stderr and the log so the user
	// can paste it manually.
	fmt.Fprintf(os.Stderr, "cannot open browser, visit %s manually\n", url)
}

// newLogger writes to both the log file and stderr.
//
// stderr matters for diagnosis: when the log directory is redirected or
// unwritable, the file stays silent and the only clue left is the console.
func newLogger() (*log.Logger, func()) {
	dir, err := configDir()

	if err != nil {
		return log.New(os.Stderr, "", log.LstdFlags), func() {}
	}

	logDir := filepath.Join(dir, "logs")
	_ = os.MkdirAll(logDir, 0o755)

	path := filepath.Join(logDir, "stream32.log")

	// Rotate at 2 MB so the file cannot grow without bound.
	if info, err := os.Stat(path); err == nil && info.Size() > 2<<20 {
		_ = os.Remove(path + ".1")
		_ = os.Rename(path, path+".1")
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)

	if err != nil {
		return log.New(os.Stderr, "", log.LstdFlags), func() {}
	}

	logger := log.New(io.MultiWriter(file, os.Stderr), "", log.LstdFlags)
	return logger, func() { file.Close() }
}

// ensureWritableTemp guarantees os.TempDir() points somewhere this process can
// actually create files. The systray library drops a temporary icon there on
// Windows; if %TEMP% is denied, SetIcon fails and the tray never appears.
func ensureWritableTemp() {
	candidate := os.TempDir()
	probe := filepath.Join(candidate, "stream32-write-probe")

	if err := os.WriteFile(probe, []byte("ok"), 0o644); err == nil {
		_ = os.Remove(probe)
		return
	}

	// Fall back to a folder beside the executable, which is always writable
	// for a single-file portable app.
	executable, err := os.Executable()
	if err != nil {
		return
	}

	fallback := filepath.Join(filepath.Dir(executable), "config", "tmp")

	if err := os.MkdirAll(fallback, 0o755); err != nil {
		return
	}

	os.Setenv("TMP", fallback)
	os.Setenv("TEMP", fallback)
	os.Setenv("TMPDIR", fallback)
}

// configDir returns the directory holding decks.json and settings.json.
//
// It used to be %APPDATA%\stream32-desktop (matching the old Electron shell),
// but on this machine a non-whitelisted process cannot write anywhere under
// AppData\Roaming or AppData\Local - every open fails with "Access is denied"
// even though the files have FullControl ACLs.
//
// So config now lives in a "config" folder next to the executable. That is
// writable anywhere the single-file app can be placed, and it keeps the
// portable spirit of this build: copy the exe (and its config) together.
// An existing config under AppData is copied over on first run so users do
// not lose their decks.
func configDir() (string, error) {
	executable, err := os.Executable()

	if err != nil {
		return "", err
	}

	dir := filepath.Join(filepath.Dir(executable), "config")

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	// One-time migration from the old Electron/1.x location. Best effort:
	// if the old files cannot be read, start fresh rather than fail to boot.
	oldDir, oldErr := os.UserConfigDir()

	if oldErr == nil {
		oldBase := filepath.Join(oldDir, "stream32-desktop")

		for _, name := range []string{"decks.json", "settings.json"} {
			destination := filepath.Join(dir, name)

			if _, statErr := os.Stat(destination); statErr == nil {
				continue // never overwrite an existing new config
			}

			data, readErr := os.ReadFile(filepath.Join(oldBase, name))

			if readErr == nil {
				_ = os.WriteFile(destination, data, 0o644)
			}
		}
	}

	return dir, nil
}
