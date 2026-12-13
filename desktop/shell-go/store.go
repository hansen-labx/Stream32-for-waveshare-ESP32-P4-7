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

// writeMap writes atomically: temp file first, then replace.
//
// On Windows os.Rename fails when the destination exists, so the target is
// removed first. A backup copy is kept beforehand so a crash between the
// remove and the rename still leaves something to recover from.
func (s *Store) writeMap(name string, data map[string]any) error {
	encoded, err := json.MarshalIndent(data, "", "  ")

	if err != nil {
		return err
	}

	target := s.path(name)
	temp := target + ".tmp"

	if err := os.WriteFile(temp, encoded, 0o644); err != nil {
		return err
	}

	if _, err := os.Stat(target); err == nil {
		_ = copyFile(target, target+".bak")

		if err := os.Remove(target); err != nil {
			_ = os.Remove(temp)
			return err
		}
	}

	return os.Rename(temp, target)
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

// SaveProfile 整体保存当前激活的配置组。
func (s *Store) SaveProfile(deviceID string, profile map[string]any) (map[string]any, error) {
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
	profiles[profileID] = profile

	if err := s.writeMap("decks.json", decks); err != nil {
		return nil, err
	}

	return device, nil
}

// SaveProfiles 批量保存配置组（一次写入减少磁盘操作）。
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

	for _, raw := range updates {
		update, ok := raw.(map[string]any)

		if !ok {
			continue
		}

		profileID, ok := update["profileId"].(string)

		if !ok || profileID == "" {
			continue
		}

		profiles[profileID] = update["profile"]
	}

	if err := s.writeMap("decks.json", decks); err != nil {
		return nil, err
	}

	return device, nil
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
