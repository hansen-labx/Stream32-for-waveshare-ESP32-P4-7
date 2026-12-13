package main

// 伴随屏（companion surface）：把板子的按键状态镜像到手机/副屏上。
//
// 这一层在单文件版本里只维护注册表与转发，真正的渲染在页面端完成。
// 之前这两个接口缺失，页面调用时会抛 "后端尚未实现"，属于真实的功能缺口。

import (
	"errors"
	"sync"
)

var (
	companionMu       sync.Mutex
	companionSurfaces = map[string]map[string]any{}
)

// addCompanionSurface 注册一个伴随屏。
func (s *server) addCompanionSurface(deviceID string, spec map[string]any) (map[string]any, error) {
	if deviceID == "" {
		return nil, errors.New("缺少设备 ID")
	}

	companionMu.Lock()
	companionSurfaces[deviceID] = spec
	companionMu.Unlock()

	return map[string]any{
		"deviceId": deviceID,
		"surface":  spec,
	}, nil
}

// removeCompanionSurface 注销伴随屏。页面在断开或切换设备时会调用。
func (s *server) removeCompanionSurface(deviceID string) (map[string]any, error) {
	if deviceID == "" {
		return nil, errors.New("缺少设备 ID")
	}

	companionMu.Lock()
	delete(companionSurfaces, deviceID)
	companionMu.Unlock()

	return map[string]any{"deviceId": deviceID, "removed": true}, nil
}

// sendCompanionKeyPress 把伴随屏上的按键事件转成真正的动作执行。
// down=true 时才执行，和板子侧行为一致。
func (s *server) sendCompanionKeyPress(deviceID string, index int, down bool) (map[string]any, error) {
	if deviceID == "" {
		return nil, errors.New("缺少设备 ID")
	}

	if !down {
		return map[string]any{"executed": false}, nil
	}

	// 伴随屏和板子用同一套配置：page 固定为 0，index 直接对应按键。
	action, err := resolveKeyAction(0, index)

	if err != nil {
		return nil, err
	}

	if action == nil {
		return map[string]any{"executed": false}, nil
	}

	if err := runAction(action, nil); err != nil {
		return nil, err
	}

	return map[string]any{"executed": true}, nil
}
