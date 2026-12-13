package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// dispatch 把 HTTP 方法名分派到具体实现。
//
// 方法名与旧版 preload.js 暴露给页面的接口一一对应，所以配置页代码
// 不需要为换后端做任何改动。
// errNotReady is returned when a subsystem has not been wired yet.
var errNotReady = errors.New("service not ready")

func (s *server) dispatch(method string, args []any) (any, error) {
	switch method {
	// ── 语言与显示 ──────────────────────────────────────────────────────
	case "getLanguage":
		return s.store.GetString("language", "zh-Hans"), nil
	case "setLanguage":
		return nil, s.store.SetString("language", stringArg(args, 0))
	case "getDisplaySettings":
		return s.store.DisplaySettings(), nil
	case "setDisplaySettings":
		return nil, s.store.SetDisplaySettings(mapArg(args, 0))

	// ── 开机启动 ────────────────────────────────────────────────────────
	case "getAutoStart":
		return autoStartEnabled(), nil
	case "setAutoStart":
		err := setAutoStart(boolArg(args, 0))

		if err != nil {
			s.logger.Printf("setAutoStart(%v) failed: %v", boolArg(args, 0), err)
		}

		return nil, err

	// ── 设备与 Deck ─────────────────────────────────────────────────────
	case "listDecks":
		return s.store.Decks(), nil
	case "registerDeck":
		return s.store.RegisterDevice(stringArg(args, 0), stringArg(args, 1), stringArg(args, 2))
	case "renameDeck":
		return s.store.RenameDevice(stringArg(args, 0), stringArg(args, 1))
	case "removeDeck":
		return s.store.RemoveDevice(stringArg(args, 0))
	case "saveDeck":
		// saveDeck(deviceId, profileId, profile) — three arguments, and the
		// return value is the saved profile, not the device.
		return s.store.SaveProfile(
			stringArg(args, 0),
			stringArg(args, 1),
			mapArg(args, 2),
		)
	case "saveDeckProfiles":
		// Returns profileId -> saved profile; the page uses it to refresh
		// its in-memory model.
		return s.store.SaveProfiles(stringArg(args, 0), sliceArg(args, 1))
	case "setDeckBrightness":
		return s.store.SetDeviceField(stringArg(args, 0), "brightness", arg(args, 1))
	case "setDeckCompanion":
		return s.store.SetDeviceField(stringArg(args, 0), "companion", arg(args, 1))
	case "addCompanionSurface":
		return s.addCompanionSurface(stringArg(args, 0), mapArg(args, 1))
	case "removeCompanionSurface":
		return s.removeCompanionSurface(stringArg(args, 0))
	case "sendCompanionKeyPress":
		return s.sendCompanionKeyPress(stringArg(args, 0), intArg(args, 1, 0), boolArg(args, 2))
	case "runProfileOperation":
		// Profiles and pages (create / duplicate / rename / delete / select,
		// set-active-page, app matches) all go through this one call.
		return s.store.ProfileOperation(stringArg(args, 0), mapArg(args, 1))
	case "exportDeck":
		return s.store.ExportProfile(stringArg(args, 0))
	case "importDeck":
		// 文件选择由页面用 <input type=file> 完成
		return map[string]any{"imported": false}, nil
	case "listTemplates":
		// Replaces the old plugin store: loadable key configurations.
		return s.listTemplates(), nil
	case "loadTemplate":
		return s.loadTemplate(args)

	// ── 动作执行 ────────────────────────────────────────────────────────
	case "getActionCapabilities":
		return actionCapabilities(), nil
	case "runAction":
		// runAction(action) — one argument
		return nil, runAction(mapArg(args, 0), nil)
	case "runStatusCommand":
		// runStatusCommand(command) — the argument is a plain command string
		return runStatusCommandString(stringArg(args, 0), false)
	case "runStatusJsonCommand":
		return runStatusCommandString(stringArg(args, 0), true)

	// ── 音频 ────────────────────────────────────────────────────────────
	case "listAudioOutputDevices":
		return map[string]any{"devices": listAudioDevices()}, nil
	case "listAudioApps":
		return map[string]any{"apps": []any{}}, nil

	// ── 串口：常驻链路 ──────────────────────────────────────────────────
	//
	// 串口由外壳长期持有，页面只是配置界面。关闭页面不再断开板子，
	// 按键动作由本进程执行。
	case "serialConnect":
		// serialConnect(portName) -> status
		if s.link == nil {
			return nil, errNotReady
		}

		if err := s.link.Open(stringArg(args, 0)); err != nil {
			return nil, err
		}

		return s.link.Status(), nil

	case "serialDisconnect":
		if s.link == nil {
			return nil, errNotReady
		}

		return nil, s.link.Close()

	case "serialStatus":
		if s.link == nil {
			return nil, errNotReady
		}

		return s.link.Status(), nil

	case "serialWrite":
		// serialWrite(line) -> {written: n}
		if s.link == nil {
			return nil, errNotReady
		}

		line := stringArg(args, 0)

		if !strings.HasSuffix(line, "\n") {
			line += "\n"
		}

		written, err := s.link.Write([]byte(line))

		if err != nil {
			return nil, err
		}

		return map[string]any{"written": written}, nil

	case "serialSetTarget":
		// serialSetTarget(deviceId, profileId, page)
		setActiveTarget(stringArg(args, 0), stringArg(args, 1), intArg(args, 2, 0))
		return map[string]any{"ok": true}, nil

	case "applyTarget":
		// 直接按「配置组的某一页」刷板子，绕开前端那套同步状态机。
		return s.applyTarget(
			stringArg(args, 0),
			stringArg(args, 1),
			intArg(args, 2, 0),
		)

	// ── 串口 ────────────────────────────────────────────────────────────
	//
	// 页面沿用 Electron 的两段式调用：先 selectSerialPort(id, '') 要列表，
	// 外壳把列表通过 serial:port-list 事件推回去；用户选完后页面再调
	// selectSerialPort(id, portId) 确认。串口数据本身走 Web Serial，
	// 不经过这里。
	case "selectSerialPort":
		requestID := stringArg(args, 0)
		portID := stringArg(args, 1)

		if portID == "" {
			// 第一步：列出端口并推给页面
			ports := s.serial.begin(requestID)

			s.events.publish("serial:port-list", map[string]any{
				"requestId": requestID,
				"ports":     ports,
			})

			// 页面期待这个调用返回 true 表示「请求已受理」
			return true, nil
		}

		// 第二步：确认选择
		return s.serial.complete(requestID, portID), nil

	// ── 焦点 ────────────────────────────────────────────────────────────
	case "getFocusStatus":
		return map[string]any{"available": focusSupported()}, nil
	case "getFocusSnapshot":
		return focusSnapshot(), nil

	// ── 更新 ────────────────────────────────────────────────────────────
	case "getUpdateSettings":
		return s.store.UpdateSettings(), nil
	case "setUpdateSettings":
		return nil, s.store.SetUpdateSettings(mapArg(args, 0))
	case "checkForUpdates":
		return checkForUpdates(s.store), nil
	case "installUpdate":
		openURL(repoURL + "/releases/latest")
		return nil, nil
	case "listPullRequestBuilds":
		return []any{}, nil

	// ── 板卡与社区 ──────────────────────────────────────────────────────
	case "listBoards":
		return listBoards(), nil
	case "getBoardFirmware":
		return boardFirmware(stringArg(args, 0)), nil
	case "listCommunityDecks":
		return map[string]any{"decks": []any{}}, nil
	case "installCommunityDeck":
		return nil, errors.New("社区面板请到 GitHub 的 Release 页面下载后导入")
	case "openCommunityShareGuide":
		openURL(deckShareGuide)
		return nil, nil

	// ── 插件 ────────────────────────────────────────────────────────────
	case "listPlugins":
		return listPlugins(), nil
	case "listPluginCatalog":
		return map[string]any{"plugins": []any{}}, nil
	case "installPlugin":
		return nil, errors.New("插件安装需要联网，请在设置页打开插件目录手动放入")
	case "updatePlugin", "removePlugin":
		return nil, nil

	// ── Companion ───────────────────────────────────────────────────────
	case "getCompanionSettings":
		return s.store.CompanionSettings(), nil
	case "setCompanionSettings":
		return nil, s.store.SetCompanionSettings(mapArg(args, 0))

	// ── 备份与诊断 ──────────────────────────────────────────────────────
	case "exportBackup":
		return s.exportBackup()
	case "restoreBackup":
		return map[string]any{"restored": false}, nil
	case "exportDiagnostics":
		return s.exportDiagnostics()
	case "openLogs":
		openFolder(logDirectory())
		return nil, nil
	case "logDiagnosticLine":
		s.logger.Printf("[%s] %s", stringArg(args, 0), stringArg(args, 1))
		return nil, nil

	default:
		return nil, fmt.Errorf("后端尚未实现 %s()", method)
	}
}

// ── 参数取值 ────────────────────────────────────────────────────────────────
//
// 页面传来的参数是 JSON 解出来的 any，取用时统一做一次类型收敛，
// 类型不对就返回零值，避免满屏的类型断言。

func arg(args []any, index int) any {
	if index >= len(args) {
		return nil
	}

	return args[index]
}

func stringArg(args []any, index int) string {
	if value, ok := arg(args, index).(string); ok {
		return value
	}

	return ""
}

func boolArg(args []any, index int) bool {
	if value, ok := arg(args, index).(bool); ok {
		return value
	}

	return false
}

func mapArg(args []any, index int) map[string]any {
	if value, ok := arg(args, index).(map[string]any); ok {
		return value
	}

	return nil
}

func sliceArg(args []any, index int) []any {
	if value, ok := arg(args, index).([]any); ok {
		return value
	}

	return nil
}

// ── 备份与诊断 ──────────────────────────────────────────────────────────────

// exportBackup 把配置目录里的关键文件打包成一个 JSON，
// 放到用户桌面，方便用户自己存起来。
func (s *server) exportBackup() (any, error) {
	bundle := map[string]any{
		"appVersion":  appVersion,
		"exportedAt":  time.Now().Format(time.RFC3339),
		"platform":    runtime.GOOS,
	}

	for _, name := range []string{"settings.json", "decks.json"} {
		data, err := os.ReadFile(filepath.Join(s.store.dir, name))

		if err == nil {
			bundle[name] = string(data)
		}
	}

	target := filepath.Join(desktopDir(), "stream32-backup-"+time.Now().Format("2006-01-02")+".json")

	encoded, err := jsonMarshalIndent(bundle)

	if err != nil {
		return nil, err
	}

	if err := os.WriteFile(target, encoded, 0o644); err != nil {
		return nil, err
	}

	openFolder(filepath.Dir(target))

	return map[string]any{"saved": true, "path": target}, nil
}

func (s *server) exportDiagnostics() (any, error) {
	report := map[string]any{
		"appVersion":  appVersion,
		"platform":    runtime.GOOS + "/" + runtime.GOARCH,
		"generatedAt": time.Now().Format(time.RFC3339),
		"goVersion":   runtime.Version(),
		"logTail":     tailLog(200),
	}

	target := filepath.Join(desktopDir(), "stream32-diagnostics.json")

	encoded, err := jsonMarshalIndent(report)

	if err != nil {
		return nil, err
	}

	if err := os.WriteFile(target, encoded, 0o644); err != nil {
		return nil, err
	}

	return map[string]any{"saved": true, "path": target}, nil
}

func tailLog(lines int) string {
	path := filepath.Join(logDirectory(), "stream32.log")
	data, err := os.ReadFile(path)

	if err != nil {
		return ""
	}

	all := strings.Split(string(data), "\n")

	if len(all) > lines {
		all = all[len(all)-lines:]
	}

	return strings.Join(all, "\n")
}

func desktopDir() string {
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, "Desktop")
	}

	return "."
}

func logDirectory() string {
	dir, err := configDir()

	if err != nil {
		return "."
	}

	return filepath.Join(dir, "logs")
}

// ── 跨平台外壳操作 ──────────────────────────────────────────────────────────

func openURL(url string) {
	var command string
	var args []string

	switch runtime.GOOS {
	case "windows":
		command, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		command, args = "open", []string{url}
	default:
		command, args = "xdg-open", []string{url}
	}

	_ = exec.Command(command, args...).Start()
}

func openFolder(path string) {
	var command string
	var args []string

	switch runtime.GOOS {
	case "windows":
		command, args = "explorer.exe", []string{path}
	case "darwin":
		command, args = "open", []string{path}
	default:
		command, args = "xdg-open", []string{path}
	}

	_ = exec.Command(command, args...).Start()
}

func jsonMarshalIndent(value any) ([]byte, error) {
	return jsonMarshalIndentImpl(value)
}
