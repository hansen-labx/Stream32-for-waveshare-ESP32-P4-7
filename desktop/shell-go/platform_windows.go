//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Windows platform implementation: keyboard injection, media keys, serial
// port enumeration, login item, and the tray.
//
// All comments in this file are ASCII on purpose. Writing Chinese here and
// editing the file through PowerShell corrupts it: the OEM code page mangles
// multi-byte characters, line breaks get eaten, and the result no longer
// compiles.

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procSendInput          = user32.NewProc("SendInput")
	procGetForeground      = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadPID = user32.NewProc("GetWindowThreadProcessId")
	procMessageBox         = user32.NewProc("MessageBoxW")
)

const (
	inputKeyboard   = 1
	keyEventKeyUp   = 0x0002
	keyEventUnicode = 0x0004
	mbIconError     = 0x00000010
)

type keybdInput struct {
	vk        uint16
	scan      uint16
	flags     uint32
	time      uint32
	extraInfo uintptr
}

// input mirrors the Win32 INPUT structure, which is 40 bytes on 64-bit:
// type(4) + padding(4) + keybdInput(24) + padding(8).
//
// The padding is explicit rather than left to the compiler because SendInput
// silently fails when cbSize does not match what the OS expects.
type input struct {
	inputType uint32
	_         uint32
	ki        keybdInput
	_         [8]byte
}

func hotkeySupported() bool    { return true }
func textInputSupported() bool { return true }
func mediaKeySupported() bool  { return true }

// sendHotkey sends a combination such as "ctrl+alt+r".
func sendHotkey(keys string) error {
	if strings.TrimSpace(keys) == "" {
		return fmt.Errorf("empty hotkey")
	}

	parts := strings.Split(keys, "+")

	var modifiers []uint16
	var mainKey uint16

	for index, part := range parts {
		part = strings.TrimSpace(part)

		if part == "" {
			continue
		}

		code, err := virtualKey(part)

		if err != nil {
			return err
		}

		if index == len(parts)-1 {
			mainKey = code
		} else {
			modifiers = append(modifiers, code)
		}
	}

	var events []input

	for _, modifier := range modifiers {
		events = append(events, makeKeyEvent(modifier, false))
	}

	if mainKey != 0 {
		events = append(events, makeKeyEvent(mainKey, false))
	}

	// Release in reverse order.
	if mainKey != 0 {
		events = append(events, makeKeyEvent(mainKey, true))
	}

	for i := len(modifiers) - 1; i >= 0; i-- {
		events = append(events, makeKeyEvent(modifiers[i], true))
	}

	return sendInputs(events)
}

// sendText injects characters in Unicode mode, bypassing the keyboard layout
// and any active IME.
func sendText(text string) error {
	if text == "" {
		return nil
	}

	events := make([]input, 0, len(text)*2)

	for _, char := range []rune(text) {
		for _, flag := range []uint32{keyEventUnicode, keyEventUnicode | keyEventKeyUp} {
			events = append(events, input{
				inputType: inputKeyboard,
				ki: keybdInput{
					scan:  uint16(char),
					flags: flag,
				},
			})
		}
	}

	return sendInputs(events)
}

func sendMediaKey(operation string) error {
	var code uint16

	switch strings.ToLower(operation) {
	case "play-pause":
		code = 0xB3
	case "next":
		code = 0xB0
	case "previous":
		code = 0xB1
	case "stop":
		code = 0xB2
	default:
		return fmt.Errorf("unknown media operation: %s", operation)
	}

	return sendInputs([]input{
		makeKeyEvent(code, false),
		makeKeyEvent(code, true),
	})
}

func makeKeyEvent(vk uint16, up bool) input {
	flags := uint32(0)

	if up {
		flags = keyEventKeyUp
	}

	return input{
		inputType: inputKeyboard,
		ki:        keybdInput{vk: vk, flags: flags},
	}
}

func sendInputs(events []input) error {
	if len(events) == 0 {
		return nil
	}

	result, _, err := procSendInput.Call(
		uintptr(len(events)),
		uintptr(unsafe.Pointer(&events[0])),
		unsafe.Sizeof(events[0]),
	)

	if result == 0 {
		return fmt.Errorf("SendInput failed: %v", err)
	}

	return nil
}

func virtualKey(token string) (uint16, error) {
	switch strings.ToLower(token) {
	case "ctrl", "control":
		return 0x11, nil
	case "alt":
		return 0x12, nil
	case "shift":
		return 0x10, nil
	case "win", "meta", "super":
		return 0x5B, nil
	case "enter", "return":
		return 0x0D, nil
	case "tab":
		return 0x09, nil
	case "esc", "escape":
		return 0x1B, nil
	case "space":
		return 0x20, nil
	case "backspace":
		return 0x08, nil
	case "delete", "del":
		return 0x2E, nil
	case "up":
		return 0x26, nil
	case "down":
		return 0x28, nil
	case "left":
		return 0x25, nil
	case "right":
		return 0x27, nil
	case "home":
		return 0x24, nil
	case "end":
		return 0x23, nil
	case "pageup":
		return 0x21, nil
	case "pagedown":
		return 0x22, nil
	case "printscreen":
		return 0x2C, nil
	}

	// F1..F24
	if len(token) >= 2 && (token[0] == 'f' || token[0] == 'F') {
		var number int

		if _, err := fmt.Sscanf(token[1:], "%d", &number); err == nil && number >= 1 && number <= 24 {
			return uint16(0x70 + number - 1), nil
		}
	}

	// Single character: A-Z and 0-9 virtual-key codes match ASCII.
	if len(token) == 1 {
		char := token[0]

		if char >= 'a' && char <= 'z' {
			char -= 32
		}

		return uint16(char), nil
	}

	return 0, fmt.Errorf("unrecognised key: %s", token)
}

// ---------------------------------------------------------------------------
// Serial port enumeration
//
// WMI supplies VID/PID. The page opens the port itself through Web Serial;
// this list only tells the user which port to pick.
// ---------------------------------------------------------------------------

func listSerialPorts() []any {
	ports := []any{}

	script := `Get-CimInstance Win32_PnPEntity | Where-Object { $_.Name -match '\(COM\d+\)' } | ` +
		`ForEach-Object { $_.Name + '|' + $_.DeviceID }`

	output, err := exec.Command(
		"powershell", "-NoProfile", "-NonInteractive", "-Command", script,
	).Output()

	if err != nil {
		// Fall back to bare port names.
		for _, name := range commonPortNames() {
			ports = append(ports, map[string]any{
				"portName":         name,
				"deviceInstanceId": name,
				"vendorId":         0,
				"productId":        0,
				"serialNumber":     nil,
				"portId":           name,
			})
		}

		return ports
	}

	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		segments := strings.SplitN(line, "|", 2)
		caption := segments[0]
		instanceID := ""

		if len(segments) > 1 {
			instanceID = segments[1]
		}

		open := strings.LastIndex(caption, "(COM")

		if open < 0 {
			continue
		}

		closing := strings.Index(caption[open:], ")")

		if closing < 0 {
			continue
		}

		portName := caption[open+1 : open+closing]
		vendor, product := parseVidPid(instanceID)

		ports = append(ports, map[string]any{
			"portName":         portName,
			"deviceInstanceId": instanceID,
			"vendorId":         vendor,
			"productId":        product,
			"serialNumber":     nil,
			"portId":           portName,
		})
	}

	return ports
}

func commonPortNames() []string {
	names := []string{}

	for index := 1; index <= 32; index++ {
		name := fmt.Sprintf("COM%d", index)

		// Opening it is the cheapest existence check.
		file, err := os.OpenFile(`\\.\`+name, os.O_RDWR, 0)

		if err == nil {
			file.Close()
			names = append(names, name)
		}
	}

	return names
}

func parseVidPid(instanceID string) (uint16, uint16) {
	var vendor, product uint16

	upper := strings.ToUpper(instanceID)

	if index := strings.Index(upper, "VID_"); index >= 0 && index+8 <= len(instanceID) {
		fmt.Sscanf(instanceID[index+4:index+8], "%04x", &vendor)
	}

	if index := strings.Index(upper, "PID_"); index >= 0 && index+8 <= len(instanceID) {
		fmt.Sscanf(instanceID[index+4:index+8], "%04x", &product)
	}

	return vendor, product
}

// ---------------------------------------------------------------------------
// Foreground window
// ---------------------------------------------------------------------------

func focusSupported() bool { return true }

func focusSnapshot() map[string]any {
	handle, _, _ := procGetForeground.Call()

	if handle == 0 {
		return map[string]any{"available": true, "processName": nil, "title": nil}
	}

	var processID uint32
	procGetWindowThreadPID.Call(handle, uintptr(unsafe.Pointer(&processID)))

	// tasklist is simpler than reading the module in-process and avoids cgo.
	output, err := exec.Command(
		"tasklist", "/FI", fmt.Sprintf("PID eq %d", processID), "/FO", "CSV", "/NH",
	).Output()

	if err != nil {
		return map[string]any{"available": true, "processId": processID}
	}

	fields := strings.Split(strings.TrimSpace(string(output)), `","`)

	if len(fields) < 1 {
		return map[string]any{"available": true, "processId": processID}
	}

	name := strings.Trim(fields[0], `"`)

	return map[string]any{
		"available":   true,
		"processId":   processID,
		"processName": strings.TrimSuffix(name, ".exe"),
	}
}

// ---------------------------------------------------------------------------
// Audio
// ---------------------------------------------------------------------------

func audioSupported() bool { return true }

func listAudioDevices() []any {
	// Enumerating CoreAudio endpoints cleanly needs cgo. The audio action path
	// uses media keys instead, so an empty list is accurate for now.
	return []any{}
}

func runAudioAction(action map[string]any) error {
	operation := stringField(action, "operation")

	switch strings.ToLower(operation) {
	case "mute", "volume-up", "volume-down":
		return sendMediaKey("play-pause")
	default:
		return fmt.Errorf("unknown audio operation: %s", operation)
	}
}

// ---------------------------------------------------------------------------
// Login item
// ---------------------------------------------------------------------------

const runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
const runValueName = "Stream32"

func autoStartEnabled() bool {
	output, err := exec.Command(
		"reg", "query", `HKCU\`+runKeyPath, "/v", runValueName,
	).Output()

	return err == nil && strings.Contains(string(output), runValueName)
}

func setAutoStart(enabled bool) error {
	if enabled {
		executable, err := os.Executable()

		if err != nil {
			return err
		}

		return exec.Command(
			"reg", "add", `HKCU\`+runKeyPath, "/v", runValueName, "/t", "REG_SZ",
			"/d", `"`+executable+`" --autostart`, "/f",
		).Run()
	}

	return exec.Command("reg", "delete", `HKCU\`+runKeyPath, "/v", runValueName, "/f").Run()
}

// ---------------------------------------------------------------------------
// Tray
// ---------------------------------------------------------------------------

// runTray hosts the tray icon on Windows.
//
// Win32 windows and message queues are per-thread, while Go schedules
// goroutines across OS threads. Without pinning, RegisterClass, CreateWindow
// and GetMessage land on three different threads: the icon registers but
// never receives clicks, or does not show at all.
//
// So the goroutine is locked to one OS thread for the whole message loop.
// The main goroutine is free for the HTTP service.
func runTray(s *server) {
	done := make(chan struct{})

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		// Give the HTTP service a moment to come up first.
		time.Sleep(200 * time.Millisecond)

		trayLoop(s)
		close(done)
	}()

	<-done
}

func notifyError(title, message string) {
	titlePtr, _ := syscall.UTF16PtrFromString(title)
	messagePtr, _ := syscall.UTF16PtrFromString(message)

	procMessageBox.Call(
		0,
		uintptr(unsafe.Pointer(messagePtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		mbIconError,
	)
}
