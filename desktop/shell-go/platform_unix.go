//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// macOS 与 Linux 的共用实现。
//
// 与 Windows 的差别：
//   - 键盘注入需要各平台自己的机制，这里先只支持「启动程序 / 打开网址 /
//     执行命令 / 多步序列」，热键与文本输入返回明确错误
//   - 托盘用系统自带的辅助手段（macOS 用 osascript 提示，Linux 无托盘）
//   - 开机启动写各自的 autostart 位置

func hotkeySupported() bool    { return false }
func textInputSupported() bool { return false }
func mediaKeySupported() bool  { return false }
func audioSupported() bool     { return false }
func focusSupported() bool     { return false }

func sendHotkey(keys string) error {
	return fmt.Errorf("当前平台暂不支持发送快捷键，请改用「启动程序」或「打开网址」动作")
}

func sendText(text string) error {
	return fmt.Errorf("当前平台暂不支持输入文本")
}

func sendMediaKey(operation string) error {
	return fmt.Errorf("当前平台暂不支持媒体键")
}

func runAudioAction(action map[string]any) error {
	return fmt.Errorf("当前平台暂不支持音频控制")
}

func focusSnapshot() map[string]any {
	return map[string]any{
		"available": false,
		"reason":    "当前平台暂未实现焦点检测",
	}
}

// ── 串口枚举 ────────────────────────────────────────────────────────────────

func listSerialPorts() []any {
	ports := []any{}

	var candidates []string

	if runtime.GOOS == "darwin" {
		candidates = globDevices("/dev/cu.*")
	} else {
		candidates = append(globDevices("/dev/ttyUSB*"), globDevices("/dev/ttyACM*")...)
	}

	for _, name := range candidates {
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

func globDevices(pattern string) []string {
	matches, err := filepathGlob(pattern)

	if err != nil {
		return nil
	}

	return matches
}

// ── 音频设备 ────────────────────────────────────────────────────────────────

func listAudioDevices() []any {
	return []any{}
}

// ── 开机启动 ────────────────────────────────────────────────────────────────

func autoStartEnabled() bool {
	path := autoStartPath()

	if path == "" {
		return false
	}

	_, err := os.Stat(path)
	return err == nil
}

func setAutoStart(enabled bool) error {
	path := autoStartPath()

	if path == "" {
		return fmt.Errorf("当前平台不支持开机启动")
	}

	if !enabled {
		err := os.Remove(path)

		if os.IsNotExist(err) {
			return nil
		}

		return err
	}

	executable, err := os.Executable()

	if err != nil {
		return err
	}

	if err := os.MkdirAll(dirOf(path), 0o755); err != nil {
		return err
	}

	content := buildAutoStartEntry(executable)
	return os.WriteFile(path, []byte(content), 0o644)
}

func autoStartPath() string {
	home, err := os.UserHomeDir()

	if err != nil {
		return ""
	}

	if runtime.GOOS == "darwin" {
		return home + "/Library/LaunchAgents/com.stream32.desktop.plist"
	}

	return home + "/.config/autostart/stream32.desktop"
}

func buildAutoStartEntry(executable string) string {
	if runtime.GOOS == "darwin" {
		return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>com.stream32.desktop</string>
  <key>ProgramArguments</key>
  <array>
    <string>` + executable + `</string>
    <string>--autostart</string>
  </array>
  <key>RunAtLoad</key><true/>
</dict>
</plist>
`
	}

	return `[Desktop Entry]
Type=Application
Name=Stream32
Exec="` + executable + `" --autostart
X-GNOME-Autostart-enabled=true
`
}

// ── 托盘 ────────────────────────────────────────────────────────────────────



// ── 小工具 ──────────────────────────────────────────────────────────────────

func filepathGlob(pattern string) ([]string, error) {
	return filepathGlobImpl(pattern)
}

func dirOf(path string) string {
	index := strings.LastIndexAny(path, `/\`)

	if index < 0 {
		return "."
	}

	return path[:index]
}

var _ = exec.Command

func sendHotkeyParts(parts []string) error { return fmt.Errorf("hotkeys are not supported on this platform") }
func sendMouseClick(button string, clicks int) error { return fmt.Errorf("mouse actions are not supported on this platform") }
func sendMouseMove(x, y int, absolute bool) error { return fmt.Errorf("mouse actions are not supported on this platform") }
func sendMouseScroll(x, y int, direction string) error { return fmt.Errorf("mouse actions are not supported on this platform") }

func mouseSupported() bool { return false }
