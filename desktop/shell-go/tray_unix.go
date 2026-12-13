//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// On macOS and Linux the tray uses native GUI toolkits that need cgo, which
// would break single-file cross-compilation. Instead these platforms run
// headless: the service starts, opens the config page in the browser, and
// stays alive in the background. Bookmark http://127.0.0.1:17650/ to reopen.
//
// Windows gets the full systray menu (see tray.go).

func runTray(s *server) {
	fmt.Printf("%s is running. Config page: %s\n", appName, s.baseURL)
	fmt.Println("Bookmark the URL above. Press Ctrl+C to quit.")

	// Keep the HTTP service alive.
	select {}
}

func notifyError(title, message string) {
	fmt.Fprintf(os.Stderr, "%s: %s\n", title, message)
}

func copyToClipboard(text string) {
	// Best-effort: try the platform clipboard command.
	var command string
	var args []string

	switch runtime.GOOS {
	case "darwin":
		command, args = "pbcopy", nil
	default:
		command, args = "xclip", []string{"-selection", "clipboard"}
	}

	cmd := exec.Command(command, args...)
	cmd.Stdin = strings.NewReader(text)

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "clipboard unavailable: %v (address: %s)\n", err, text)
	}
}

func (s *server) openConfigPage() {
	openBrowser(s.baseURL)
}
