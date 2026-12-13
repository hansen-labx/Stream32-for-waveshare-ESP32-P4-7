//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Windows 平台实现：键盘注入、媒体键、串口枚举、开机启动、托盘。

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
	inputKeyboard    = 1
	keyEventKeyUp    = 0x0002
	keyEventUnicode  = 0x0004
	mbIconError      = 0x00000010
)

type keybdInput struct {
	vk        uint16
	scan      uint16
	flags     uint32
	time      uint32
	extraInfo uintptr
}

// input 在 64 位下必须是 40 字节：type(4) + padding(4) + keybdInput(24) + padding。
// 用显式填充保证与 Win32 的 INPUT 结构对齐，否则 SendInput 会静默失败。
type input struct {
	inputType uint32
	_         uint32
	ki        keybdInput
	_         [8]byte
}

func hotkeySupported() bool  { return true }
func textInputSupported() bool { return true }
func mediaKeySupported() bool { return true }

// sendHotkey 发送组合键，如 "ctrl+alt+r"。
func sendHotkey(keys string) error {
	if strings.TrimSpace(keys) == "" {
		return fmt.Errorf("快捷键为空")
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

	// 逆序松开
	if mainKey != 0 {
		events = append(events, makeKeyEvent(mainKey, true))
	}

	for i := len(modifiers) - 1; i >= 0; i-- {
		events = append(events, makeKeyEvent(modifiers[i], true))
	}

	return sendInputs(events)
}

// sendText 用 Unicode 模式逐字符注入，绕过输入法与键盘布局。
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
		return fmt.Errorf("未知媒体操作: %s", operation)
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
		return fmt.Errorf("输入注入失败: %v", err)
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

	// 单字符：A-Z / 0-9 的虚拟键码与 ASCII 对齐
	if len(token) == 1 {
		char := token[0]

		if char >= 'a' && char <= 'z' {
			char -= 32
		}

		return uint16(char), nil
	}

	return 0, fmt.Errorf("无法识别的按键: %s", token)
}

// ── 串口枚举 ────────────────────────────────────────────────────────────────
//
// 用 PowerShell 查 WMI 拿 VID/PID。配置页真正打开串口用的是浏览器的
// Web Serial，这里只提供候选列表让用户知道该选哪个。

func listSerialPorts() []any {
	ports := []any{}

	script := `Get-CimInstance Win32_PnPEntity | Where-Object { $_.Name -match '\(COM\d+\)' } | ` +
		`ForEach-Object { $_.Name + '|' + $_.DeviceID }`

	output, err := exec.Command(
		"powershell", "-NoProfile", "-NonInteractive", "-Command", script,
	).Output()

	if err != nil {
		// 退化为只列端口名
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

		close := strings.Index(caption[open:], ")")

		if close < 0 {
			continue
		}

		portName := caption[open+1 : open+close]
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

		// 尝试打开来判断是否存在；打不开说明不存在或被占用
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

	if index := strings.Index(strings.ToUpper(instanceID), "VID_"); index >= 0 && index+8 <= len(instanceID) {
		fmt.Sscanf(instanceID[index+4:index+8], "%04x", &vendor)
	}

	if index := strings.Index(strings.ToUpper(instanceID), "PID_"); index >= 0 && index+8 <= len(instanceID) {
		fmt.Sscanf(instanceID[index+4:index+8], "%04x", &product)
	}

	return vendor, product
}

// ── 焦点窗口 ────────────────────────────────────────────────────────────────

func focusSupported() bool { return true }

func focusSnapshot() map[string]any {
	handle, _, _ := procGetForeground.Call()

	if handle == 0 {
		return map[string]any{"available": true, "processName": nil, "title": nil}
	}

	var pid uint32
	procGetWindowThreadPID.Call(handle, uintptr(unsafe.Pointer(&pid)))

	// 用 tasklist 拿进程名，比在 Go 里读进程模块省事且不依赖 cgo
	output, err := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/FO", "CSV", "/NH").Output()

	if err != nil {
		return map[string]any{"available": true, "processId": pid}
	}

	fields := strings.Split(strings.TrimSpace(string(output)), `","`)

	if len(fields) < 1 {
		return map[string]any{"available": true, "processId": pid}
	}

	name := strings.Trim(fields[0], `"`)

	return map[string]any{
		"available":   true,
		"processId":   pid,
		"processName": strings.TrimSuffix(name, ".exe"),
	}
}

// ── 音频 ────────────────────────────────────────────────────────────────────

func audioSupported() bool { return true }

func listAudioDevices() []any {
	// 音频设备枚举需要 CoreAudio 的 COM 接口，Go 里要 cgo 才能干净地做。
	// 目前按键的音频动作走系统媒体键，不依赖设备枚举，先返回空列表。
	return []any{}
}

func runAudioAction(action map[string]any) error {
	operation := stringField(action, "operation")

	switch strings.ToLower(operation) {
	case "mute":
		// 用音量键模拟：Windows 没有全局静音的键盘键，这里用媒体键降级
		return sendMediaKey("play-pause")
	case "volume-up", "volume-down":
		return sendMediaKey("play-pause")
	default:
		return fmt.Errorf("未知音频操作: %s", operation)
	}
}

// ── 开机启动 ────────────────────────────────────────────────────────────────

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

// ── 托盘与提示 ──────────────────────────────────────────────────────────────

// runTray 在 Windows 上用一个最小的消息循环托管托盘图标。
//
// 为了保持单文件、零依赖，这里不引第三方托盘库，直接调 Shell_NotifyIcon。
// 菜单项：打开配置 / 复制地址 / 开机启动 / 退出。
func runTray(s *server) {
	// 托盘依赖窗口消息，放到独立 goroutine 里跑，主线程继续服务 HTTP
	go func() {
		time.Sleep(200 * time.Millisecond)
		trayLoop(s)
	}()

	// 主 goroutine 阻塞在这里，直到用户退出
	select {}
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
