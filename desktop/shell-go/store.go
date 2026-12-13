package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Store 负责读写配置目录下的两个文件：
//
//	settings.json —— 语言、显示、更新通道、开机启动等应用设置
//	decks.json    —— 设备与按键布局
//
// 两个文件的格式与旧版 Electron 外壳完全一致。这样用户从 1.x 升级到 2.0
// 时，之前编排的页面、按键、设备昵称都还在，不需要重新配一遍。
type Store struct {
	mu  sync.Mutex
	dir string
}

func NewStore() (*Store, error) {
	dir, err := configDir()

	if err != nil {
		return nil, err
	}

	return &Store{dir: dir}, nil
}

func (s *Store) path(name string) string {
	return filepath.Join(s.dir, name)
}

// readMap 读一个 JSON 对象。文件不存在或内容坏掉时返回空 map，
// 让调用方用默认值继续，而不是直接报错中断。
func (s *Store) readMap(name string) map[string]any {
	data, err := os.ReadFile(s.path(name))

	if err != nil {
		return map[string]any{}
	}

	var parsed map[string]any

	if err := json.Unmarshal(data, &parsed); err != nil {
		return map[string]any{}
	}

	if parsed == nil {
		return map[string]any{}
	}

	return parsed
}

// writeMap writes the JSON file in place.
//
// An earlier version wrote a .tmp and renamed it. On this machine that
// reliably fails with "Access is denied" on the .tmp file: real-time
// antivirus locks the newly created file before Go can finish writing it.
// Writing the destination directly avoids creating a new file at all. The
// existing file already has the right ACL and is not quarantined, so the
// write goes through.
func (s *Store) writeMap(name string, data map[string]any) error {
	encoded, err := json.MarshalIndent(data, "", "  ")

	if err != nil {
		return err
	}

	target := s.path(name)

	// Keep one backup before overwriting. Best effort: a failed backup must
	// not block the actual save.
	if existing, err := os.ReadFile(target); err == nil {
		_ = os.WriteFile(target+".bak", existing, 0o644)
	}

	// Real-time antivirus briefly locks newly touched files. A single
	// WriteFile can then fail with "Access is denied" even though the same
	// write succeeds a millisecond later. Retry with a short backoff instead
	// of surfacing a spurious error to the user.
	var lastErr error

	for attempt := 0; attempt < 8; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(25*attempt) * time.Millisecond)
		}

		if err := os.WriteFile(target, encoded, 0o644); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}

	return fmt.Errorf("写入失败 [%s]: %w", target, lastErr)
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)

	if err != nil {
		return err
	}

	return os.WriteFile(to, data, 0o644)
}

// ── 通用设置 ────────────────────────────────────────────────────────────────

func (s *Store) GetString(key, fallback string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	settings := s.readMap("settings.json")
	value, ok := settings[key]

	if !ok || value == nil {
		return fallback
	}

	if text, ok := value.(string); ok {
		return text
	}

	return fmt.Sprint(value)
}

func (s *Store) SetString(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	settings := s.readMap("settings.json")
	settings[key] = value
	return s.writeMap("settings.json", settings)
}

// ── 显示设置 ────────────────────────────────────────────────────────────────

func (s *Store) DisplaySettings() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()

	settings := s.readMap("settings.json")
	display, _ := settings["display"].(map[string]any)

	return map[string]any{
		"brightnessPercent": numberOr(display, "brightnessPercent", 100),
		"idleTimeoutMinutes": numberOr(display, "idleTimeoutMinutes", 10),
		"sleepWhenLocked":    boolOr(display, "sleepWhenLocked", true),
		"machineLocked":      false,
	}
}

func (s *Store) SetDisplaySettings(incoming map[string]any) error {
	if incoming == nil {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	settings := s.readMap("settings.json")
	settings["display"] = map[string]any{
		"brightnessPercent": numberOr(incoming, "brightnessPercent", 100),
		"idleTimeoutMinutes": numberOr(incoming, "idleTimeoutMinutes", 10),
		"sleepWhenLocked":    boolOr(incoming, "sleepWhenLocked", true),
	}

	return s.writeMap("settings.json", settings)
}

// ── 更新设置 ────────────────────────────────────────────────────────────────

func (s *Store) UpdateSettings() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()

	settings := s.readMap("settings.json")
	channel := "stable"

	if value, ok := settings["updateChannel"].(string); ok && value != "" {
		channel = value
	}

	return map[string]any{
		"updateChannel": channel,
		"developerMode": boolOr(settings, "developerMode", false),
		"version":       appVersion,
	}
}

func (s *Store) SetUpdateSettings(incoming map[string]any) error {
	if incoming == nil {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	settings := s.readMap("settings.json")

	if value, ok := incoming["updateChannel"].(string); ok {
		settings["updateChannel"] = value
	}

	if value, ok := incoming["developerMode"].(bool); ok {
		settings["developerMode"] = value
	}

	return s.writeMap("settings.json", settings)
}

// ── Companion ───────────────────────────────────────────────────────────────

func (s *Store) CompanionSettings() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()

	settings := s.readMap("settings.json")
	companion, _ := settings["companion"].(map[string]any)

	host := "127.0.0.1"

	if value, ok := companion["host"].(string); ok && value != "" {
		host = value
	}

	return map[string]any{
		"enabled": boolOr(companion, "enabled", false),
		"host":    host,
		"port":    numberOr(companion, "port", 16622),
	}
}

func (s *Store) SetCompanionSettings(incoming map[string]any) error {
	if incoming == nil {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	settings := s.readMap("settings.json")
	settings["companion"] = incoming
	return s.writeMap("settings.json", settings)
}

// ── Deck 数据 ───────────────────────────────────────────────────────────────

// Decks 返回完整的 decks.json 内容。
// Settings returns the raw settings.json contents.
// The resident serial link reads the last known port list from here so it
// can reconnect the board without the configuration page being open.
func (s *Store) Settings() map[string]any {
	return s.readMap("settings.json")
}

func (s *Store) Decks() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()

	decks := s.readMap("decks.json")

	if _, ok := decks["devices"]; !ok {
		decks["devices"] = map[string]any{}
	}

	if _, ok := decks["version"]; !ok {
		decks["version"] = 2
	}

	return decks
}

// RegisterDevice 登记一台设备。已存在时复用旧记录，
// 但板卡型号不一致说明插错了板，要明确报错。
func (s *Store) RegisterDevice(deviceID, boardID, name string) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	decks := s.readMap("decks.json")
	devices := ensureDevices(decks)

	if existing, ok := devices[deviceID].(map[string]any); ok {
		savedBoard, _ := existing["boardId"].(string)

		if savedBoard != "" && savedBoard != boardID {
			return nil, errors.New("已连接的板卡与保存的配置不一致，请检查是否插错了设备")
		}

		return existing, nil
	}

	if name == "" {
		name = deviceID
	}

	device := map[string]any{
		"name":             name,
		"boardId":          boardID,
		"activeProfileId":  "default",
		"defaultProfileId": "default",
		"companion":        map[string]any{"enabled": false, "rows": 3, "cols": 3},
		"brightness":       nil,
		"profiles": map[string]any{
			"default": map[string]any{
				"name":        "Default",
				"boardId":     boardID,
				"appMatches":  map[string]any{},
				"activePage":  0,
				"defaultPage": 0,
				"keyPx":       map[string]any{},
				"pages": []any{
					map[string]any{
						"name":       "主页",
						"appMatches": map[string]any{},
						"rows":       4,
						"cols":       5,
						"keys":       []any{},
					},
				},
			},
		},
	}

	devices[deviceID] = device

	if err := s.writeMap("decks.json", decks); err != nil {
		return nil, err
	}

	return device, nil
}

func (s *Store) RenameDevice(deviceID, name string) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	decks := s.readMap("decks.json")
	devices := ensureDevices(decks)

	device, ok := devices[deviceID].(map[string]any)

	if !ok {
		return nil, fmt.Errorf("设备不存在: %s", deviceID)
	}

	device["name"] = name

	if err := s.writeMap("decks.json", decks); err != nil {
		return nil, err
	}

	return device, nil
}

func (s *Store) RemoveDevice(deviceID string) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	decks := s.readMap("decks.json")
	devices := ensureDevices(decks)
	delete(devices, deviceID)

	if err := s.writeMap("decks.json", decks); err != nil {
		return nil, err
	}

	return decks, nil
}

// SaveProfile saves one profile by an explicit profile ID.
//
// The return value matters: the page assigns the result straight back into
// this.devices[deviceId].profiles[profileId]. Returning the device here (as
// an earlier version did) corrupts the in-memory model and every subsequent
// edit fails in confusing ways.
func (s *Store) SaveProfile(deviceID, profileID string, profile map[string]any) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if profileID == "" || profile == nil {
		return nil, errors.New("保存配置组的参数无效")
	}

	decks := s.readMap("decks.json")
	devices := ensureDevices(decks)

	device, ok := devices[deviceID].(map[string]any)

	if !ok {
		return nil, fmt.Errorf("设备不存在: %s", deviceID)
	}

	profiles := ensureMap(device, "profiles")
	profiles[profileID] = profile

	if err := s.writeMap("decks.json", decks); err != nil {
		return nil, err
	}

	return profile, nil
}

// SaveProfiles saves several profiles at once.
//
// Returns a map of profileId -> saved profile. The page iterates this map to
// refresh its in-memory model, so the shape must match exactly.
func (s *Store) SaveProfiles(deviceID string, updates []any) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	decks := s.readMap("decks.json")
	devices := ensureDevices(decks)

	device, ok := devices[deviceID].(map[string]any)

	if !ok {
		return nil, fmt.Errorf("设备不存在: %s", deviceID)
	}

	profiles := ensureMap(device, "profiles")
	saved := map[string]any{}

	for _, raw := range updates {
		update, ok := raw.(map[string]any)

		if !ok {
			continue
		}

		profileID, ok := update["profileId"].(string)

		if !ok || profileID == "" {
			continue
		}

		profile := update["profile"]
		profiles[profileID] = profile
		saved[profileID] = profile
	}

	if err := s.writeMap("decks.json", decks); err != nil {
		return nil, err
	}

	return saved, nil
}

// ProfileOperation implements the profile/page operations the editor uses.
//
// This used to be a stub that returned {"ok":true} without doing anything,
// which broke add/duplicate/rename/delete of profiles and every page-level
// edit that goes through an operation instead of a direct save.
func (s *Store) ProfileOperation(deviceID string, operation map[string]any) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if operation == nil {
		return nil, errors.New("配置组操作无效")
	}

	decks := s.readMap("decks.json")
	devices := ensureDevices(decks)

	device, ok := devices[deviceID].(map[string]any)

	if !ok {
		return nil, fmt.Errorf("设备不存在: %s", deviceID)
	}

	profiles := ensureMap(device, "profiles")
	opType, _ := operation["type"].(string)
	profileID, _ := operation["profileId"].(string)

	pageIndex := -1

	// Page arrives as float64 over JSON, but a direct caller may pass an int.
	// Accept both so the operation behaves the same in tests and in production.
	switch value := operation["page"].(type) {
	case float64:
		pageIndex = int(value)
	case int:
		pageIndex = value
	}

	// requireProfile returns the named profile or an error.
	requireProfile := func() (map[string]any, error) {
		profile, ok := profiles[profileID].(map[string]any)

		if !ok {
			return nil, errors.New("配置组不存在")
		}

		return profile, nil
	}

	// requireProfilePage returns the named profile plus a valid page index.
	requireProfilePage := func() (map[string]any, map[string]any, error) {
		profile, err := requireProfile()

		if err != nil {
			return nil, nil, err
		}

		pages, _ := profile["pages"].([]any)

		if pageIndex < 0 || pageIndex >= len(pages) {
			return nil, nil, errors.New("页面不存在")
		}

		page, ok := pages[pageIndex].(map[string]any)

		if !ok {
			return nil, nil, errors.New("页面不存在")
		}

		return profile, page, nil
	}

	switch opType {
	case "select":
		profile, err := requireProfile()

		if err != nil {
			return nil, err
		}

		_ = profile
		device["activeProfileId"] = profileID

	case "focus-select":
		profile, _, err := requireProfilePage()

		if err != nil {
			return nil, err
		}

		device["activeProfileId"] = profileID
		profile["activePage"] = pageIndex

	case "set-active-page":
		profile, _, err := requireProfilePage()

		if err != nil {
			return nil, err
		}

		profile["activePage"] = pageIndex

	case "set-default":
		if _, err := requireProfile(); err != nil {
			return nil, err
		}

		device["defaultProfileId"] = profileID

	case "set-default-page":
		profile, _, err := requireProfilePage()

		if err != nil {
			return nil, err
		}

		profile["defaultPage"] = pageIndex

	case "set-app-match":
		profile, err := requireProfile()

		if err != nil {
			return nil, err
		}

		matches := ensureMap(profile, "appMatches")
		applyAppMatch(matches, operation, errors.New("应用匹配平台无效"))

	case "set-page-app-match":
		_, page, err := requireProfilePage()

		if err != nil {
			return nil, err
		}

		matches := ensureMap(page, "appMatches")
		applyAppMatch(matches, operation, errors.New("应用匹配平台无效"))

	case "create":
		if len(profiles) >= 16 {
			return nil, errors.New("最多支持 16 个配置组")
		}

		name := profileName(operation["name"])
		newID := uniqueProfileID(profiles, name)

		boardID, _ := device["boardId"].(string)
		profiles[newID] = newDefaultProfile(boardID, name)
		device["activeProfileId"] = newID

	case "duplicate":
		if len(profiles) >= 16 {
			return nil, errors.New("最多支持 16 个配置组")
		}

		source, err := requireProfile()

		if err != nil {
			return nil, err
		}

		sourceName, _ := source["name"].(string)
		name := profileName(sourceName + " copy")
		newID := uniqueProfileID(profiles, name)

		clone := deepCopyMap(source)
		clone["name"] = name
		profiles[newID] = clone
		device["activeProfileId"] = newID

	case "rename":
		profile, err := requireProfile()

		if err != nil {
			return nil, err
		}

		name := profileName(operation["name"])

		for id, raw := range profiles {
			if id == profileID {
				continue
			}

			other, _ := raw.(map[string]any)
			otherName, _ := other["name"].(string)

			if strings.EqualFold(otherName, name) {
				return nil, errors.New("同一设备下配置组名称不能重复")
			}
		}

		profile["name"] = name

	case "delete":
		if _, err := requireProfile(); err != nil {
			return nil, err
		}

		if len(profiles) <= 1 {
			return nil, errors.New("最后一个配置组不能删除")
		}

		remaining := []string{}

		for id := range profiles {
			if id != profileID {
				remaining = append(remaining, id)
			}
		}

		sort.Strings(remaining)

		wasActive := device["activeProfileId"] == profileID
		wasDefault := device["defaultProfileId"] == profileID

		delete(profiles, profileID)

		if wasDefault {
			device["defaultProfileId"] = remaining[0]
		}

		if wasActive {
			device["activeProfileId"] = device["defaultProfileId"]
		}

	default:
		return nil, fmt.Errorf("未知的配置组操作: %s", opType)
	}

	if err := s.writeMap("decks.json", decks); err != nil {
		return nil, err
	}

	return device, nil
}

// applyAppMatch stores or clears an app-match rule.
func applyAppMatch(matches map[string]any, operation map[string]any, platformError error) {
	platform, _ := operation["platform"].(string)

	if platform != "win32" && platform != "darwin" && platform != "linux" {
		return
	}

	rule, hasRule := operation["rule"]

	if rule == nil && hasRule {
		delete(matches, platform)
		return
	}

	if ruleMap, ok := rule.(map[string]any); ok {
		matches[platform] = ruleMap
	}
}

// newDefaultProfile builds the same one-page profile the original app does.
func newDefaultProfile(boardID, name string) map[string]any {
	return map[string]any{
		"name":        name,
		"boardId":     boardID,
		"appMatches":  map[string]any{},
		"activePage":  0,
		"defaultPage": 0,
		"keyPx":       map[string]any{},
		"pages": []any{
			map[string]any{
				"name":       "主页",
				"appMatches": map[string]any{},
				"rows":       4,
				"cols":       5,
				"keys":       []any{},
			},
		},
	}
}

func profileName(value any) string {
	if text, ok := value.(string); ok && strings.TrimSpace(text) != "" {
		return text
	}

	return "Profile"
}

// uniqueProfileID mirrors the original slug + numeric-suffix scheme.
func uniqueProfileID(profiles map[string]any, name string) string {
	base := profileIDBase(name)

	if _, exists := profiles[base]; !exists {
		return base
	}

	for suffix := 2; suffix <= 32; suffix++ {
		ending := fmt.Sprintf("-%d", suffix)
		candidate := base

		if len(candidate)+len(ending) > 32 {
			candidate = candidate[:32-len(ending)]
		}

		candidate += ending

		if _, exists := profiles[candidate]; !exists {
			return candidate
		}
	}

	return base
}

func profileIDBase(name string) string {
	var builder strings.Builder

	for _, char := range strings.ToLower(name) {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') {
			builder.WriteRune(char)
		} else if builder.Len() > 0 {
			builder.WriteByte('-')
		}
	}

	result := strings.Trim(builder.String(), "-")

	if result == "" {
		return "profile"
	}

	if len(result) > 32 {
		result = result[:32]
	}

	return result
}

// deepCopyMap copies nested JSON-shaped data so duplicating a profile does
// not alias the source's pages and keys.
func deepCopyMap(source map[string]any) map[string]any {
	encoded, err := json.Marshal(source)

	if err != nil {
		return source
	}

	var result map[string]any

	if err := json.Unmarshal(encoded, &result); err != nil {
		return source
	}

	return result
}

// SetDeviceField 更新设备的单个字段（亮度、Companion 等）。
func (s *Store) SetDeviceField(deviceID, field string, value any) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	decks := s.readMap("decks.json")
	devices := ensureDevices(decks)

	if device, ok := devices[deviceID].(map[string]any); ok {
		device[field] = value

		if err := s.writeMap("decks.json", decks); err != nil {
			return nil, err
		}
	}

	return decks, nil
}

// ExportProfile 导出当前激活的配置组，用于分享或备份。
func (s *Store) ExportProfile(deviceID string) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	decks := s.readMap("decks.json")
	devices := ensureDevices(decks)

	device, ok := devices[deviceID].(map[string]any)

	if !ok {
		return nil, fmt.Errorf("设备不存在: %s", deviceID)
	}

	profileID := "default"

	if value, ok := device["activeProfileId"].(string); ok && value != "" {
		profileID = value
	}

	profiles := ensureMap(device, "profiles")
	profile, ok := profiles[profileID].(map[string]any)

	if !ok {
		return nil, errors.New("该设备没有可导出的配置组")
	}

	return profile, nil
}

// ── 小工具 ──────────────────────────────────────────────────────────────────

func ensureDevices(decks map[string]any) map[string]any {
	return ensureMap(decks, "devices")
}

func ensureMap(parent map[string]any, key string) map[string]any {
	if existing, ok := parent[key].(map[string]any); ok {
		return existing
	}

	created := map[string]any{}
	parent[key] = created
	return created
}

func numberOr(data map[string]any, key string, fallback float64) float64 {
	if data == nil {
		return fallback
	}

	if value, ok := data[key].(float64); ok {
		return value
	}

	return fallback
}

func boolOr(data map[string]any, key string, fallback bool) bool {
	if data == nil {
		return fallback
	}

	if value, ok := data[key].(bool); ok {
		return value
	}

	return fallback
}

// SortedKeys 便于调试时打印目录内容。
func SortedKeys(data map[string]any) []string {
	keys := make([]string, 0, len(data))

	for key := range data {
		keys = append(keys, key)
	}

	sort.Strings(keys)
	return keys
}

// TrimForLog 把长字符串截断，避免日志被整页 HTML 撑爆。
func TrimForLog(text string, limit int) string {
	text = strings.ReplaceAll(text, "\n", " ")

	if len(text) <= limit {
		return text
	}

	return text[:limit] + "…"
}
