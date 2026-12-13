package main

// 配置应用器：把「当前配置组的当前页」直接写进板子。
//
// 为什么需要这个：deck-runtime.js 那套同步状态机（sessions /
// committedProfileId / profileInputBlocked / syncRunning）在切换配置组时
// 会中途放弃同步，留下"布局发了但没下发 page"的半成品状态。表现：
//   切换配置组后板子显示上一组的画面，要再点一次翻页才正确；
//   切页时报 "The device profile is still syncing."
//
// 这里提供一条独立的、幂等的应用路径，不依赖前端任何会话状态。

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
)

// 板子当前实际显示的是哪一页。用于跳过多余的切页重建（那是闪屏来源）。
var (
	residentBoardPageMu sync.Mutex
	residentBoardPage   = -1
)

func residentBoardPageGet() int {
	residentBoardPageMu.Lock()
	defer residentBoardPageMu.Unlock()

	return residentBoardPage
}

func residentBoardPageSet(page int) {
	residentBoardPageMu.Lock()
	residentBoardPage = page
	residentBoardPageMu.Unlock()
}

// applyTarget 把指定配置组的指定页推给板子。
//
// 下发顺序（每一步都必要，多一步就会闪）：
//  1. 板子不在该页时，先发 page 切过去
//  2. 发该页 layout（固件只暂存，不重绘）
//  3. 发 page 提交，固件此时重建一次网格 —— 这是最终画面
//
// 第 3 步只重建一次，所以切换是"旧画面 → 新画面"一帧完成。
// 板子已在该页时跳过第 1 步，重复应用同一目标不会有多余重建。
func (s *server) applyTarget(deviceID, profileID string, page int) (map[string]any, error) {
	if s.link == nil {
		return nil, errors.New("串口未就绪")
	}

	if connected, _ := s.link.Status()["connected"].(bool); !connected {
		return nil, errors.New("板子未连接")
	}

	profile, err := s.profileSnapshot(deviceID, profileID)

	if err != nil {
		return nil, err
	}

	pages, _ := profile["pages"].([]any)

	if len(pages) == 0 {
		return nil, errors.New("该配置组没有页面")
	}

	if page < 0 || page >= len(pages) {
		page = 0
	}

	pageMap, _ := pages[page].(map[string]any)

	if pageMap == nil {
		return nil, errors.New("页面数据无效")
	}

	// 1. 需要时才切页
	if residentBoardPageGet() != page {
		if err := s.writeLine(map[string]any{"type": "page", "index": page}); err != nil {
			return nil, err
		}
	}

	// 2. 下发按键（固件暂存）
	layout, err := buildLayoutLine(pageMap, page, len(pages))

	if err != nil {
		return nil, err
	}

	if err := s.writeLine(layout); err != nil {
		return nil, err
	}

	// 3. 提交：固件收到 page 才重建网格，这是唯一的最终重建
	if err := s.writeLine(map[string]any{"type": "page", "index": page}); err != nil {
		return nil, err
	}

	residentBoardPageSet(page)
	setActiveTarget(deviceID, profileID, page)

	return map[string]any{
		"deviceId":  deviceID,
		"profileId": profileID,
		"page":      page,
		"pages":     len(pages),
		"applied":   true,
	}, nil
}

// writeLine 序列化一行 JSON 并写进常驻串口。
func (s *server) writeLine(message map[string]any) error {
	encoded, err := json.Marshal(message)

	if err != nil {
		return err
	}

	_, err = s.link.Write(append(encoded, '\n'))

	return err
}

// profileSnapshot 读取某个配置组的定义。
func (s *server) profileSnapshot(deviceID, profileID string) (map[string]any, error) {
	decks := s.store.Decks()
	devices, _ := decks["devices"].(map[string]any)

	device, _ := devices[deviceID].(map[string]any)

	if device == nil {
		return nil, fmt.Errorf("设备不存在: %s", deviceID)
	}

	profiles, _ := device["profiles"].(map[string]any)

	profile, _ := profiles[profileID].(map[string]any)

	if profile == nil {
		return nil, fmt.Errorf("配置组不存在: %s", profileID)
	}

	return profile, nil
}

// buildLayoutLine 把配置里的一页转成固件认识的 layout 消息。
func buildLayoutLine(page map[string]any, pageIndex, pageCount int) (map[string]any, error) {
	rows := intField(page, "rows", 0)
	cols := intField(page, "cols", 0)

	if rows <= 0 || cols <= 0 {
		return nil, errors.New("页面行列数无效")
	}

	rawKeys, _ := page["keys"].([]any)

	keys := make([]any, 0, len(rawKeys))

	for _, raw := range rawKeys {
		key, _ := raw.(map[string]any)

		if key == nil {
			continue
		}

		index := intField(key, "index", -1)

		if index < 0 || index >= rows*cols {
			continue
		}

		encoded := map[string]any{"index": index}

		if label, _ := key["label"].(string); label != "" {
			encoded["label"] = label
		}

		if color, _ := key["color"].(string); strings.HasPrefix(color, "#") {
			encoded["color"] = color
		}

		if labelColor, _ := key["labelColor"].(string); strings.HasPrefix(labelColor, "#") {
			encoded["labelColor"] = labelColor
		}

		if goPage, ok := key["goPage"]; ok {
			encoded["goPage"] = goPage
		}

		keys = append(keys, encoded)
	}

	return map[string]any{
		"type": "layout",
		"page": pageIndex,
		"of":   pageCount,
		"rows": rows,
		"cols": cols,
		"keys": keys,
	}, nil
}
