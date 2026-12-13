package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// 本文件集中放「平台相关」的实现，按构建标签分成三个文件：
//
//	platform_windows.go
//	platform_darwin.go
//	platform_linux.go
//
// 这里只放各平台共用的部分和接口约定。

const (
	repoOwner = "hansen-labx"
	repoName  = "Stream32-for-waveshare-ESP32-P4-7"

	repoURL        = "https://github.com/" + repoOwner + "/" + repoName
	releasesBase   = repoURL + "/releases/download"
	releasesAPI    = "https://api.github.com/repos/" + repoOwner + "/" + repoName + "/releases?per_page=30"
	deckShareGuide = repoURL + "/blob/main/decks/README.md"
)

func jsonMarshalIndentImpl(value any) ([]byte, error) {
	return json.MarshalIndent(value, "", "  ")
}

// ── 动作执行 ────────────────────────────────────────────────────────────────

// actionCapabilities reports what the action editor may offer.
//
// Shape matters: the editor indexes capabilities by the action's coreType and
// reads `.available` / `.reason` off the entry. Returning bare booleans makes
// every action render as "Not supported on this platform".
func actionCapabilities() map[string]any {
	yes := func() map[string]any { return map[string]any{"available": true, "reason": ""} }

	return map[string]any{
		"platform": runtime.GOOS,
		"launch":   yes(),
		"url":      yes(),
		"hotkey":   capability(hotkeySupported(), "当前平台不支持发送键盘快捷键"),
		"text":     capability(textInputSupported(), "当前平台不支持输入文字"),
		"media":    capability(mediaKeySupported(), "当前平台不支持媒体键"),
		"audio":    capability(audioSupported(), "当前平台不支持音量控制"),
		"mouse":    capability(mouseSupported(), "当前平台不支持鼠标动作"),
		"multi":    yes(),
		"sequence": yes(),
		"page":     yes(),
		"profile":  yes(),
		"sleep":    yes(),
		"clean":    yes(),
		"plugin":   yes(),
	}
}

func capability(available bool, reason string) map[string]any {
	if available {
		return map[string]any{"available": true, "reason": ""}
	}

	return map[string]any{"available": false, "reason": reason}
}

// runAction 执行一个按键动作。
//
// 支持的类型与页面里的动作编辑器一致。遇到未实现的类型会返回明确错误，
// 页面会把错误显示在对应按键上，而不是静默失败。
func runAction(action map[string]any, context map[string]any) error {
	if action == nil {
		return errors.New("动作不能为空")
	}

	actionType, _ := action["type"].(string)

	switch actionType {
	case "", "none":
		return nil

	case "launch":
		// The page sends {type:"launch", command:"..."}.
		return launchApp(action)

	case "url":
		url, _ := action["url"].(string)

		if url == "" {
			return errors.New("网址动作为空")
		}

		openURL(url)
		return nil

	case "hotkey":
		// Page sends {type, key, alt, ctrl, meta, shift} - NOT a "keys" string.
		return sendHotkeyAction(action)

	case "text":
		text, _ := action["text"].(string)
		return sendText(text)

	case "mouse":
		return runMouseAction(action)

	case "media":
		// Page sends {type, command} where command is one of the MEDIA_VK keys.
		command := stringField(action, "command")
		if command == "" {
			command = stringField(action, "operation") // legacy alias
		}
		return sendMediaKey(command)

	case "audio":
		return runAudioAction(action)

	case "multi", "sequence":
		// Renderer-only actions arrive already expanded, but accept both.
		go runSequence(action, context)
		return nil

	case "page":
		// 翻到指定页：告诉板子切页（板子自己也会处理 goPage，这里覆盖
		// 主机侧指定的页码）。
		pageIndex := intField(action, "page", 0)

		// 先记状态再发消息：有没有串口链路是两回事，主机侧的当前页
		// 必须始终跟着用户操作走，否则后续动作会解析到旧页的按键上。
		setActivePage(pageIndex)

		if serialTargetLink != nil {
			line := fmt.Sprintf("{\"type\":\"page\",\"index\":%d}\n", pageIndex)
			_, _ = serialTargetLink.Write([]byte(line))
		}

		return nil

	case "profile":
		// 切配置组：换掉常驻进程解析动作时用的目标配置组。
		profileID := stringField(action, "profileId")

		if profileID == "" {
			return errors.New("切换配置组缺少 profileId")
		}

		deviceID, _, page := getActiveTarget()
		setActiveTarget(deviceID, profileID, page)

		if serialTargetLink != nil {
			_ = serialTargetLink.PushProfile(profileID)
		}

		return nil

	case "sleep":
		// 熄屏：让板子关背光，行为和页面的 Sleep 一致。
		if serialTargetLink != nil {
			line := "{\"type\":\"display\",\"awake\":false}\n"
			_, _ = serialTargetLink.Write([]byte(line))
		}

		return nil

	case "clean":
		// 清屏锁定：板子进入擦屏模式，触摸被吞掉直到长按退出。
		if serialTargetLink != nil {
			line := "{\"type\":\"clean\",\"active\":true}\n"
			_, _ = serialTargetLink.Write([]byte(line))
		}

		return nil

	case "plugin":
		return errors.New("插件动作需要插件系统支持，当前版本暂未启用")

	default:
		return fmt.Errorf("动作类型 %s 尚未实现", actionType)
	}
}

// sendHotkeyAction translates the page's {key, ctrl, alt, shift, meta} form
// into the modifier+key sequence used by the platform input injector.
func sendHotkeyAction(action map[string]any) error {
	keyName := stringField(action, "key")

	if keyName == "" {
		return errors.New("快捷键缺少主键")
	}

	parts := []string{}

	if boolField(action, "ctrl") {
		parts = append(parts, "ctrl")
	}

	if boolField(action, "alt") {
		parts = append(parts, "alt")
	}

	if boolField(action, "shift") {
		parts = append(parts, "shift")
	}

	if boolField(action, "meta") {
		parts = append(parts, "win")
	}

	parts = append(parts, "down:"+keyName)

	return sendHotkeyParts(parts)
}

// runMouseAction implements the four mouse operations the editor offers.
func runMouseAction(action map[string]any) error {
	operation := stringField(action, "operation")

	switch operation {
	case "click":
		button := stringField(action, "button")
		if button == "" {
			button = "left"
		}
		clicks := intField(action, "clicks", 1)
		if clicks < 1 {
			clicks = 1
		}
		return sendMouseClick(button, clicks)

	case "move-absolute":
		return sendMouseMove(intField(action, "x", 0), intField(action, "y", 0), true)

	case "move-relative":
		return sendMouseMove(intField(action, "x", 0), intField(action, "y", 0), false)

	case "scroll":
		return sendMouseScroll(
			intField(action, "x", 0),
			intField(action, "y", 0),
			stringField(action, "direction"),
		)

	default:
		return fmt.Errorf("未知的鼠标操作: %s", operation)
	}
}

func boolField(data map[string]any, key string) bool {
	value, _ := data[key].(bool)
	return value
}

func intField(data map[string]any, key string, fallback int) int {
	switch value := data[key].(type) {
	case float64:
		return int(value)
	case int:
		return value
	default:
		return fallback
	}
}

func launchApp(action map[string]any) error {
	target := firstNonEmpty(
		stringField(action, "target"),
		stringField(action, "path"),
		stringField(action, "command"),
	)

	if target == "" {
		return errors.New("启动动作缺少目标")
	}

	// 用户填的命令可能长这样（都是从桌面快捷方式里抄来的真实值）：
	//   %windir%\system32\notepad.exe
	//   "C:\Program Files\Google\Chrome\Application\chrome.exe" --arg
	// 直接交给 exec.Command 会分别因为「环境变量没展开」和「引号+参数被当成
	// 一个文件名」而失败 —— 表现就是按了键没反应。
	target = os.ExpandEnv(strings.TrimSpace(target))

	program, programArgs := splitCommandLine(target)

	args := stringField(action, "args")

	if args != "" {
		programArgs = append(programArgs, strings.Fields(args)...)
	}

	// 路径确实存在才直接启动；否则交给系统 shell 解析
	// （能处理 PATH 里的命令、.lnk 快捷方式、以及带空格的路径）。
	if _, statErr := os.Stat(program); statErr == nil {
		command := exec.Command(program, programArgs...)

		if cwd := stringField(action, "cwd"); cwd != "" {
			command.Dir = cwd
		}

		return command.Start()
	}

	return launchViaShell(target, args, stringField(action, "cwd"))
}

// splitCommandLine 把 "路径" 参数... 拆成可执行文件和参数。
//
// 规则：以引号开头时取到配对的收尾引号为止，其余按空格切分；没有引号时
// 整串当可执行文件，参数由调用方另行提供。
func splitCommandLine(line string) (string, []string) {
	trimmed := strings.TrimSpace(line)

	if strings.HasPrefix(trimmed, `"`) {
		rest := trimmed[1:]

		if end := strings.Index(rest, `"`); end >= 0 {
			program := rest[:end]
			tail := strings.TrimSpace(rest[end+1:])

			if tail == "" {
				return program, nil
			}

			return program, strings.Fields(tail)
		}

		// 引号没配对上：把引号去掉当路径用
		return rest, nil
	}

	// 没有引号但路径里带空格、且确实存在 —— 整串就是路径
	if _, err := os.Stat(trimmed); err == nil {
		return trimmed, nil
	}

	fields := strings.Fields(trimmed)

	if len(fields) <= 1 {
		return trimmed, nil
	}

	// 首段是存在的文件就当成「程序 + 参数」
	if _, err := os.Stat(fields[0]); err == nil {
		return fields[0], fields[1:]
	}

	return trimmed, nil
}

func runCommand(action map[string]any) error {
	command := stringField(action, "command")

	if command == "" {
		return errors.New("命令动作缺少命令行")
	}

	args := stringField(action, "args")

	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", command+" "+args)
	} else {
		cmd = exec.Command("sh", "-c", command+" "+args)
	}

	return cmd.Start()
}

// runSequence 在后台按顺序执行多步动作，每步之间按 delayMs 等待。
//
// 放后台是为了不让一个带延时的序列把 HTTP 请求卡住。
func runSequence(action map[string]any, context map[string]any) {
	steps, _ := action["steps"].([]any)

	for _, raw := range steps {
		step, ok := raw.(map[string]any)

		if !ok {
			continue
		}

		if err := runAction(step, context); err != nil {
			continue
		}

		delay := 0

		if value, ok := step["delayMs"].(float64); ok {
			delay = int(value)
		}

		if delay > 0 {
			if delay > 10000 {
				delay = 10000
			}

			time.Sleep(time.Duration(delay) * time.Millisecond)
		}
	}
}

// runStatusCommand 执行一条命令取回输出，用于按键上的实时状态显示。
// runStatusCommandString executes a command string directly. The original
// preload passes a bare string, not an action object.
func runStatusCommandString(command string, asJSON bool) (any, error) {
	if strings.TrimSpace(command) == "" {
		return nil, errors.New("状态命令为空")
	}

	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}

	output, err := cmd.Output()

	if err != nil {
		return map[string]any{"error": err.Error()}, nil
	}

	text := strings.TrimSpace(string(output))

	if !asJSON {
		return text, nil
	}

	var parsed any

	if err := json.Unmarshal([]byte(text), &parsed); err != nil {
		return map[string]any{"raw": text}, nil
	}

	return parsed, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}

	return ""
}

func stringField(data map[string]any, key string) string {
	if value, ok := data[key].(string); ok {
		return value
	}

	return ""
}

// ── 更新检查 ────────────────────────────────────────────────────────────────

// checkForUpdates 查 GitHub 的最新 Release 并和当前版本比。
//
// 不用自动下载安装：这个程序是单文件，用户直接下新的 exe 覆盖就行，
// 做成自动更新反而要引入签名和权限问题。
func checkForUpdates(store *Store) map[string]any {
	latest, err := latestReleaseTag()

	if err != nil {
		return map[string]any{
			"state":   "error",
			"message": "检查更新失败：" + err.Error(),
			"version": appVersion,
		}
	}

	if compareVersions(latest, appVersion) <= 0 {
		return map[string]any{
			"state":   "current",
			"message": "已是最新版本（" + appVersion + "）",
			"version": appVersion,
		}
	}

	return map[string]any{
		"state":   "available",
		"message": "有新版本 " + latest + "，可在 Release 页面下载",
		"version": appVersion,
		"latest":  latest,
		"url":     repoURL + "/releases/latest",
	}
}

func latestReleaseTag() (string, error) {
	body, err := httpGet(releasesAPI, 10*time.Second)

	if err != nil {
		return "", err
	}

	var releases []struct {
		TagName string `json:"tag_name"`
	}

	if err := json.Unmarshal(body, &releases); err != nil {
		return "", err
	}

	if len(releases) == 0 {
		return "", errors.New("没有找到任何发布版本")
	}

	return strings.TrimPrefix(releases[0].TagName, "v"), nil
}

// compareVersions 比较两个 x.y.z 版本号，返回 -1 / 0 / 1。
func compareVersions(left, right string) int {
	parse := func(text string) []int {
		parts := strings.Split(strings.TrimPrefix(text, "v"), ".")

		numbers := make([]int, 3)

		for i := 0; i < 3 && i < len(parts); i++ {
			// 预发布后缀（如 -nightly.1）直接忽略，只比主版本号
			clean := strings.SplitN(parts[i], "-", 2)[0]
			numbers[i], _ = strconv.Atoi(clean)
		}

		return numbers
	}

	leftParts := parse(left)
	rightParts := parse(right)

	for i := 0; i < 3; i++ {
		if leftParts[i] > rightParts[i] {
			return 1
		}

		if leftParts[i] < rightParts[i] {
			return -1
		}
	}

	return 0
}

// ── 板卡目录 ────────────────────────────────────────────────────────────────

// listBoards 返回本仓库内置的板卡信息。
//
// 原版从 GitHub 拉远程目录；这里改成内置，因为目前只有一块板，
// 拉远程只会让「板卡列表」在断网时变成空白。
func listBoards() map[string]any {
	return map[string]any{
		"boards": []any{
			map[string]any{
				"id":      "waveshare-esp32-p4-wifi6-touch-lcd-7b",
				"name":    "Waveshare ESP32-P4-WIFI6-Touch-LCD-7B",
				"display": "1024x600 7\"",
				"chip":    "ESP32-P4",
				"rows":    10,
				"cols":    10,
				"pages":   8,
				"firmware": map[string]any{
					"version": "0.1.0",
					"file":    "waveshare-esp32-p4-wifi6-touch-lcd-7b-0.1.0.bin",
					"url": releasesBase +
						"/v2.0.0/waveshare-esp32-p4-wifi6-touch-lcd-7b-0.1.0.bin",
				},
			},
		},
		"source": "builtin",
	}
}

func boardFirmware(boardID string) map[string]any {
	if boardID != "waveshare-esp32-p4-wifi6-touch-lcd-7b" {
		return nil
	}

	return map[string]any{
		"version": "0.1.0",
		"file":    "waveshare-esp32-p4-wifi6-touch-lcd-7b-0.1.0.bin",
		"url": releasesBase +
			"/v2.0.0/waveshare-esp32-p4-wifi6-touch-lcd-7b-0.1.0.bin",
	}
}

// ── 插件 ────────────────────────────────────────────────────────────────────

func pluginDir() string {
	dir, err := configDir()

	if err != nil {
		return "."
	}

	path := dir + string(os.PathSeparator) + "plugins"
	_ = os.MkdirAll(path, 0o755)
	return path
}

// listPlugins returns the action-plugin catalog the editor expects.
//
// The editor reads three fields: plugins, errors (its length is shown as a
// warning count) and userDirectory (displayed in the install hint). Omitting
// errors/userDirectory makes setCatalog throw "Cannot read properties of
// undefined (reading 'length')" and the whole action picker fails to load.
func listPlugins() map[string]any {
	dir := pluginDir()

	result := map[string]any{
		"plugins":       []any{},
		"errors":        []any{},
		"builtIn":       []any{},
		"userDirectory": dir,
		"source":        "local",
	}

	entries, err := os.ReadDir(dir)

	if err != nil {
		return result
	}

	plugins := make([]any, 0, len(entries))
	errors := make([]any, 0)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		data, readErr := os.ReadFile(filepath.Join(dir, entry.Name()))

		if readErr != nil {
			errors = append(errors, map[string]any{
				"file":  entry.Name(),
				"error": readErr.Error(),
			})
			continue
		}

		var manifest map[string]any

		if err := json.Unmarshal(data, &manifest); err != nil {
			errors = append(errors, map[string]any{
				"file":  entry.Name(),
				"error": "不是合法的 JSON: " + err.Error(),
			})
			continue
		}

		plugins = append(plugins, manifest)
	}

	result["plugins"] = plugins
	result["errors"] = errors

	return result
}
