package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// Built-in action templates.
//
// The old app shipped a "plugin store" that downloaded declarative JSON
// manifests describing hotkey / media / text / URL actions. That store is
// replaced here: the useful part of those manifests is the action definition,
// so they become loadable key configurations instead.
//
// Each template carries one or more keys with a label, colour and action.
// Loading checks the current page's grid: if the template fits it is applied
// to the first N slots; if not, the caller gets an explicit "too large"
// error naming the required rows/columns.

type keyTemplate struct {
	Index int            `json:"index"`
	Label string         `json:"label"`
	Color string         `json:"color,omitempty"`
	LabelColor string    `json:"labelColor,omitempty"`
	Action map[string]any `json:"action,omitempty"`
}

type actionTemplate struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Category    string        `json:"category"`
	Rows        int           `json:"rows"`
	Cols        int           `json:"cols"`
	Keys        []keyTemplate `json:"keys"`
	Source      string        `json:"source"`
}

// builtinTemplates mirrors the shapes of the upstream curated plugins.
// Values match the action schemas the page validates, so a loaded key is
// indistinguishable from one the user configured by hand.
func builtinTemplates() []actionTemplate {
	return []actionTemplate{
		{
			ID: "web-search", Name: "网页搜索", Category: "Web",
			Description: "打开搜索引擎并填入关键词（原 Web Search 插件）",
			Rows: 1, Cols: 2, Source: "原版插件 Web Search",
			Keys: []keyTemplate{
				{Index: 0, Label: "搜索", Color: "#172630", LabelColor: "#f3f7f9",
					Action: map[string]any{"type": "url", "url": "https://duckduckgo.com/"}},
				{Index: 1, Label: "GitHub", Color: "#172630", LabelColor: "#f3f7f9",
					Action: map[string]any{"type": "url", "url": "https://github.com/"}},
			},
		},
		{
			ID: "media-controls", Name: "媒体控制", Category: "Media",
			Description: "播放/暂停、上一曲、下一曲、静音、音量",
			Rows: 1, Cols: 5, Source: "内置",
			Keys: []keyTemplate{
				{Index: 0, Label: "⬅ 上一曲", Action: map[string]any{"type": "media", "command": "previous"}},
				{Index: 1, Label: "▶/⏸", Action: map[string]any{"type": "media", "command": "play-pause"}},
				{Index: 2, Label: "下一曲 ➡", Action: map[string]any{"type": "media", "command": "next"}},
				{Index: 3, Label: "静音", Action: map[string]any{"type": "media", "command": "mute"}},
				{Index: 4, Label: "音量+", Action: map[string]any{"type": "media", "command": "volume-up"}},
			},
		},
		{
			ID: "window-shortcuts", Name: "窗口快捷键", Category: "Keyboard",
			Description: "常用系统快捷键",
			Rows: 2, Cols: 3, Source: "内置",
			Keys: []keyTemplate{
				{Index: 0, Label: "复制", Action: map[string]any{"type": "hotkey", "key": "C", "ctrl": true}},
				{Index: 1, Label: "粘贴", Action: map[string]any{"type": "hotkey", "key": "V", "ctrl": true}},
				{Index: 2, Label: "全选", Action: map[string]any{"type": "hotkey", "key": "A", "ctrl": true}},
				{Index: 3, Label: "撤销", Action: map[string]any{"type": "hotkey", "key": "Z", "ctrl": true}},
				{Index: 4, Label: "任务管理", Action: map[string]any{"type": "hotkey", "key": "Escape", "ctrl": true, "shift": true}},
				{Index: 5, Label: "锁屏", Action: map[string]any{"type": "hotkey", "key": "L", "meta": true}},
			},
		},
		{
			ID: "quick-launch", Name: "快速启动", Category: "Launcher",
			Description: "常用程序启动项，按需修改命令",
			Rows: 1, Cols: 3, Source: "内置",
			Keys: []keyTemplate{
				{Index: 0, Label: "资源管理器", Action: map[string]any{"type": "launch", "command": "explorer"}},
				{Index: 1, Label: "记事本", Action: map[string]any{"type": "launch", "command": "notepad"}},
				{Index: 2, Label: "计算器", Action: map[string]any{"type": "launch", "command": "calc"}},
			},
		},
		{
			ID: "audio-mixer", Name: "音量控制", Category: "Audio",
			Description: "精确音量、静音、麦克风静音与音量加减",
			Rows: 1, Cols: 5, Source: "内置",
			Keys: []keyTemplate{
				{Index: 0, Label: "静音", Action: map[string]any{"type": "audio", "operation": "mute", "state": true}},
				{Index: 1, Label: "取消静音", Action: map[string]any{"type": "audio", "operation": "mute", "state": false}},
				{Index: 2, Label: "音量 50%", Action: map[string]any{"type": "audio", "operation": "set-volume", "volume": 50}},
				{Index: 3, Label: "音量加", Action: map[string]any{"type": "media", "command": "volume-up"}},
				{Index: 4, Label: "音量减", Action: map[string]any{"type": "media", "command": "volume-down"}},
			},
		},
		{
			ID: "mouse-controls", Name: "鼠标控制", Category: "Mouse",
			Description: "左键点击、右键点击、滚轮上下",
			Rows: 2, Cols: 2, Source: "内置",
			Keys: []keyTemplate{
				{Index: 0, Label: "左键单击", Action: map[string]any{"type": "mouse", "operation": "click", "button": "left", "clicks": 1}},
				{Index: 1, Label: "右键单击", Action: map[string]any{"type": "mouse", "operation": "click", "button": "right", "clicks": 1}},
				{Index: 2, Label: "滚轮向上", Action: map[string]any{"type": "mouse", "operation": "scroll", "direction": "up"}},
				{Index: 3, Label: "滚轮向下", Action: map[string]any{"type": "mouse", "operation": "scroll", "direction": "down"}},
			},
		},
		{
			ID: "text-snippets", Name: "文字片段", Category: "Text",
			Description: "一键输入常用文本，按需修改内容",
			Rows: 1, Cols: 3, Source: "内置",
			Keys: []keyTemplate{
				{Index: 0, Label: "邮箱", Action: map[string]any{"type": "text", "text": "hello@example.com"}},
				{Index: 1, Label: "签名", Action: map[string]any{"type": "text", "text": "谢谢！"}},
				{Index: 2, Label: "日期", Action: map[string]any{"type": "text", "text": "2026-"}},
			},
		},
		{
			ID: "system-controls", Name: "系统控制", Category: "System",
			Description: "锁屏、休眠、清屏、截屏组合动作",
			Rows: 2, Cols: 2, Source: "内置",
			Keys: []keyTemplate{
				{Index: 0, Label: "锁屏", Action: map[string]any{"type": "hotkey", "key": "L", "meta": true}},
				{Index: 1, Label: "休眠", Action: map[string]any{"type": "sleep"}},
				{Index: 2, Label: "清屏", Action: map[string]any{"type": "clean"}},
				{Index: 3, Label: "截屏", Action: map[string]any{"type": "hotkey", "key": "S", "meta": true, "shift": true}},
			},
		},
		{
			ID: "page-navigation", Name: "页面导航", Category: "Deck",
			Description: "跳转到指定页面、切换配置组",
			Rows: 1, Cols: 2, Source: "内置",
			Keys: []keyTemplate{
				{Index: 0, Label: "回主页", Action: map[string]any{"type": "page", "page": 0}},
				{Index: 1, Label: "下一页", Action: map[string]any{"type": "page", "page": 1}},
			},
		},
		{
			ID: "multi-action-demo", Name: "组合动作示例", Category: "Macro",
			Description: "按顺序执行多个动作并带延时（示例：打开计算器后等待）",
			Rows: 1, Cols: 1, Source: "内置",
			Keys: []keyTemplate{
				{Index: 0, Label: "计算器", Action: map[string]any{
					"type": "multi",
					"steps": []any{
						map[string]any{"type": "launch", "command": "calc"},
						map[string]any{"type": "delay", "ms": 800},
					},
				}},
			},
		},
	}
}

// listTemplates returns all loadable action templates.
func (s *server) listTemplates() []any {
	templates := builtinTemplates()
	sort.Slice(templates, func(i, j int) bool {
		return templates[i].ID < templates[j].ID
	})

	result := make([]any, 0, len(templates))
	for _, item := range templates {
		result = append(result, item)
	}

	return result
}

// loadTemplate applies a template to a device profile.
//
// args: [deviceId, profileId, templateId, rows, cols]
// Returns the updated profile. If the template needs more rows or columns
// than the current page, it refuses with an explicit message instead of
// silently dropping keys.
func (s *server) loadTemplate(args []any) (any, error) {
	deviceID := stringArg(args, 0)
	profileID := stringArg(args, 1)
	templateID := stringArg(args, 2)
	rows := intArg(args, 3, 0)
	cols := intArg(args, 4, 0)

	if deviceID == "" || profileID == "" {
		return nil, errors.New("请先选择设备和配置组")
	}

	// Call builtinTemplates() exactly once - it returns a fresh slice each
	// time, so indexing across separate calls would compare and point at
	// different copies.
	templates := builtinTemplates()
	var chosen *actionTemplate

	for i := range templates {
		if templates[i].ID == templateID {
			chosen = &templates[i]
			break
		}
	}

	if chosen == nil {
		return nil, fmt.Errorf("找不到模板 %s", templateID)
	}

	if rows <= 0 || cols <= 0 {
		return nil, errors.New("请先设置页面行数与列数")
	}

	// The template's key indexes were authored against its own grid. Check
	// whether the current grid can hold them, and refuse if not.
	maxIndex := -1
	for _, key := range chosen.Keys {
		if key.Index > maxIndex {
			maxIndex = key.Index
		}
	}

	neededRows := maxIndex/cols + 1
	neededCols := maxIndex%cols + 1

	if neededRows > rows || neededCols > cols {
		return nil, fmt.Errorf(
			"格子不匹配：模板需要 %d 行 × %d 列，当前页面只有 %d 行 × %d 列，无法加载（按键会超出格子）",
			chosen.Rows, chosen.Cols, rows, cols)
	}

	// Build the keys in the shape the deck validator expects.
	keys := make([]any, 0, len(chosen.Keys))

	for _, source := range chosen.Keys {
		key := map[string]any{
			"index": source.Index,
			"label": source.Label,
		}

		if source.Color != "" {
			key["color"] = source.Color
		}

		if source.LabelColor != "" {
			key["labelColor"] = source.LabelColor
		}

		if source.Action != nil {
			// Deep-copy through JSON so a loaded key never aliases the
			// template's map.
			encoded, _ := json.Marshal(source.Action)
			var action map[string]any
			json.Unmarshal(encoded, &action)
			key["action"] = action
		}

		keys = append(keys, key)
	}

	// Persist through the same Store method the editor uses.
	// Templates replace the current page's keys.
	profileMap := map[string]any{}

	decks := s.store.Decks()
	devices, _ := decks["devices"].(map[string]any)
	device, ok := devices[deviceID].(map[string]any)

	if !ok {
		return nil, fmt.Errorf("设备不存在: %s", deviceID)
	}

	profiles, _ := device["profiles"].(map[string]any)
	profileMap, ok = profiles[profileID].(map[string]any)

	if !ok {
		return nil, fmt.Errorf("配置组不存在: %s", profileID)
	}

	pages, _ := profileMap["pages"].([]any)
	activePage, _ := profileMap["activePage"].(float64)
	pageIndex := int(activePage)

	if pageIndex < 0 || pageIndex >= len(pages) {
		pageIndex = 0
	}

	if len(pages) == 0 {
		return nil, errors.New("配置组没有任何页面")
	}

	page, ok := pages[pageIndex].(map[string]any)

	if !ok {
		return nil, errors.New("页面数据无效")
	}

	page["keys"] = keys
	page["rows"] = rows
	page["cols"] = cols

	return s.store.SaveProfile(deviceID, profileID, profileMap)
}

func intArg(args []any, index, fallback int) int {
	if index >= len(args) {
		return fallback
	}

	switch value := args[index].(type) {
	case float64:
		return int(value)
	case int:
		return value
	default:
		return fallback
	}
}
