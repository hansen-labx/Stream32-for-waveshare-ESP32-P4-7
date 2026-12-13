//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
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
	procGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
)

const (
	inputKeyboard   = 1
	inputMouse      = 0
	keyEventKeyUp   = 0x0002
	keyEventUnicode = 0x0004
	mbIconError     = 0x00000010

	// Win32 MOUSEEVENTF flags.
	mouseEventMove     = 0x0001
	mouseEventLeftDown = 0x0002
	mouseEventLeftUp   = 0x0004
	mouseEventRightDown = 0x0008
	mouseEventRightUp  = 0x0010
	mouseEventMiddleDown = 0x0020
	mouseEventMiddleUp = 0x0040
	mouseEventWheel    = 0x0800
	mouseEventAbsolute = 0x8000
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
// mouseInput mirrors Win32 MOUSEINPUT: dx, dy, mouseData, dwFlags, time,
// dwExtraInfo (24 bytes on 64-bit).
type mouseInput struct {
	dx        int32
	dy        int32
	mouseData uint32
	flags     uint32
	time      uint32
	extraInfo uintptr
}

// fullInput is a union big enough for either keyboard or mouse INPUT.
// Putting both at the same offset reproduces the native INPUT union layout.
type fullInput struct {
	inputType uint32
	_         uint32
	union     [32]byte
}

func keyboardInput(keyboard keybdInput) fullInput {
	var result fullInput
	result.inputType = inputKeyboard
	copy(result.union[:], structBytes(keyboard))
	return result
}

func mouseInputEvent(mouse mouseInput) fullInput {
	var result fullInput
	result.inputType = inputMouse
	copy(result.union[:], structBytes(mouse))
	return result
}

func structBytes(value any) []byte {
	size := unsafe.Sizeof(value)
	slice := unsafe.Slice((*byte)(unsafe.Pointer(&value)), int(size))
	return slice
}

func hotkeySupported() bool    { return true }
func textInputSupported() bool { return true }
func mediaKeySupported() bool  { return true }
func mouseSupported() bool    { return true }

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

	var events []fullInput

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

	events := make([]fullInput, 0, len(text)*2)

	for _, char := range []rune(text) {
		for _, flag := range []uint32{keyEventUnicode, keyEventUnicode | keyEventKeyUp} {
			events = append(events, keyboardInput(keybdInput{scan: uint16(char), flags: flag}))
		}
	}

	return sendInputs(events)
}


// sendMouseClick clicks a mouse button one or more times.
func sendMouseClick(button string, clicks int) error {
	var downFlag, upFlag uint32

	switch strings.ToLower(button) {
	case "right", "secondary":
		downFlag, upFlag = mouseEventRightDown, mouseEventRightUp
	case "middle":
		downFlag, upFlag = mouseEventMiddleDown, mouseEventMiddleUp
	default:
		downFlag, upFlag = mouseEventLeftDown, mouseEventLeftUp
	}

	events := []fullInput{}

	for i := 0; i < clicks; i++ {
		events = append(events,
			mouseInputEvent(mouseInput{flags: downFlag}),
			mouseInputEvent(mouseInput{flags: upFlag}),
		)
	}

	return sendInputs(events)
}

// sendMouseMove moves the cursor to an absolute position or by a relative delta.
func sendMouseMove(x, y int, absolute bool) error {
	if absolute {
		screenX := GetSystemMetrics(0)
		screenY := GetSystemMetrics(1)

		if screenX <= 0 || screenY <= 0 {
			return fmt.Errorf("cannot read screen size")
		}

		absoluteX := int32(float64(x) * 65535.0 / float64(screenX))
		absoluteY := int32(float64(y) * 65535.0 / float64(screenY))

		return sendInputs([]fullInput{
			mouseInputEvent(mouseInput{
				dx: absoluteX,
				dy: absoluteY,
				flags: mouseEventMove | mouseEventAbsolute,
			}),
		})
	}

	return sendInputs([]fullInput{
		mouseInputEvent(mouseInput{dx: int32(x), dy: int32(y), flags: mouseEventMove}),
	})
}

// sendMouseScroll sends a wheel scroll. Each notch is 120 units.
func sendMouseScroll(x, y int, direction string) error {
	notches := 1
	if direction == "down" {
		notches = -1
	}

	return sendInputs([]fullInput{
		mouseInputEvent(mouseInput{
			dx: int32(x),
			dy: int32(y),
			mouseData: uint32(int32(notches * 120)),
			flags: mouseEventWheel,
		}),
	})
}
func sendMediaKey(operation string) error {
	// Values match keymap.js MEDIA_VK exactly.
	var code uint16

	switch strings.ToLower(strings.TrimSpace(operation)) {
	case "mute":
		code = 0xAD
	case "next":
		code = 0xB0
	case "play-pause":
		code = 0xB3
	case "previous":
		code = 0xB1
	case "volume-down":
		code = 0xAE
	case "volume-up":
		code = 0xAF
	default:
		return fmt.Errorf("unknown media command: %s", operation)
	}

	return sendInputs([]fullInput{
		makeKeyEvent(code, false),
		makeKeyEvent(code, true),
	})
}

// sendHotkeyParts accepts the modifier list built from the page's boolean
// fields plus a "down:KEY" token for the main key.
func sendHotkeyParts(parts []string) error {
	if len(parts) == 0 {
		return fmt.Errorf("empty hotkey")
	}

	var modifiers []uint16
	var mainKey uint16

	for _, part := range parts {
		if strings.HasPrefix(part, "down:") {
			code, err := virtualKey(strings.TrimPrefix(part, "down:"))

			if err != nil {
				return err
			}

			mainKey = code
			continue
		}

		code, err := virtualKey(part)

		if err != nil {
			return err
		}

		modifiers = append(modifiers, code)
	}

	if mainKey == 0 {
		return fmt.Errorf("hotkey has no main key")
	}

	events := []fullInput{}

	for _, modifier := range modifiers {
		events = append(events, makeKeyEvent(modifier, false))
	}

	events = append(events, makeKeyEvent(mainKey, false))
	events = append(events, makeKeyEvent(mainKey, true))

	for i := len(modifiers) - 1; i >= 0; i-- {
		events = append(events, makeKeyEvent(modifiers[i], true))
	}

	return sendInputs(events)
}

func makeKeyEvent(vk uint16, up bool) fullInput {
	flags := uint32(0)

	if up {
		flags = keyEventKeyUp
	}

	return keyboardInput(keybdInput{vk: vk, flags: flags})
}

func sendInputs(events []fullInput) error {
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
	operation := strings.ToLower(stringField(action, "operation"))

	switch operation {
	case "mute":
		// state true/false both toggle with the system mute key; Windows has
		// no separate "unmute" virtual key.
		return sendMediaKey("mute")

	case "volume-up":
		return sendMediaKey("volume-up")

	case "volume-down":
		return sendMediaKey("volume-down")

	case "set-volume":
		// No absolute volume API without CoreAudio interop, so step toward the
		// requested level in 2% increments (each media key press is 2%).
		target := intField(action, "volume", 50)

		if target < 0 {
			target = 0
		}

		if target > 100 {
			target = 100
		}

		// Current level is unknown; move to one end first so the result is
		// deterministic, then step up to the target.
		for i := 0; i < 50; i++ {
			if err := sendMediaKey("volume-down"); err != nil {
				return err
			}
		}

		steps := target / 2

		for i := 0; i < steps; i++ {
			if err := sendMediaKey("volume-up"); err != nil {
				return err
			}
		}

		return nil

	case "set-output-device", "app-volume", "app-mute":
		return fmt.Errorf("该音频操作需要 CoreAudio 支持，当前版本暂不可用")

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
	// reg.exe returns exit code 0 when the value exists and 1 when it does
	// not. Do not parse the output text: it is localised and arrives in the
	// OEM code page, so a substring match against an ASCII name is brittle.
	return exec.Command(
		"reg", "query", `HKCU\`+runKeyPath, "/v", runValueName,
	).Run() == nil
}

func setAutoStart(enabled bool) error {
	if enabled {
		executable, err := os.Executable()

		if err != nil {
			return err
		}

		// No HideWindow: in a GUI-subsystem process this attribute can make
		// the child's console setup fail with exit status 1 on some systems.
		add := exec.Command(
			"reg", "add", `HKCU\`+runKeyPath, "/v", runValueName, "/t", "REG_SZ",
			"/d", `"`+executable+`" --autostart`, "/f",
		)
		output, err := add.CombinedOutput()
		if err != nil {
			// Surface the real reg.exe message; "exit status 1" alone tells
			// the user nothing and is impossible to diagnose.
			return fmt.Errorf("reg add failed: %v (%s)", err, strings.TrimSpace(string(output)))
		}
		return nil
	}

	remove := exec.Command("reg", "delete", `HKCU\`+runKeyPath, "/v", runValueName, "/f")
	output, err := remove.CombinedOutput()
	if err != nil {
		return fmt.Errorf("reg delete failed: %v (%s)", err, strings.TrimSpace(string(output)))
	}
	return nil
}

// ---------------------------------------------------------------------------
// Tray
// ---------------------------------------------------------------------------




func GetSystemMetrics(index int) int {
	result, _, _ := procGetSystemMetrics.Call(uintptr(index))
	return int(result)
}
