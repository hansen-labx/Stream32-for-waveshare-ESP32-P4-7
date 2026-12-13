package main

import (
	"errors"
	"log"
	"sync"
)

// 按键动作解析：把「板子上第 N 页第 M 个键」映射到配置里的 action。
//
// 板子只报 page/index，动作定义在 decks.json 里。常驻进程需要自己完成
// 这层映射，否则关掉页面后按键就没法执行。
var (
	actionStore   *Store
	actionStoreMu sync.RWMutex
)

// serialTargetLink 是当前常驻链路的引用，page/sleep/clean 这类动作需要
// 反过来给板子发消息，所以动作层要能拿到它。
var serialTargetLink *serialLink

// setSerialTargetLink 由 main 在建立链路后调用。
func setSerialTargetLink(link *serialLink) {
	serialTargetLink = link
}

// setActionStore 由 main 在启动时注入，供串口按键事件解析动作用。
func setActionStore(store *Store) {
	actionStoreMu.Lock()
	actionStore = store
	actionStoreMu.Unlock()
}

// activeDeckTarget 记录「当前应该响应哪台设备、哪个配置组」。
// 页面切换配置组时通过 API 更新它，关掉页面后这个选择依然有效。
var (
	activeDeviceID  string
	activeProfileID string
	activePage      int
	activeMu        sync.RWMutex
)

func setActiveTarget(deviceID, profileID string, page int) {
	activeMu.Lock()
	activeDeviceID = deviceID
	activeProfileID = profileID
	activePage = page
	activeMu.Unlock()
}

func setActivePage(page int) {
	activeMu.Lock()
	activePage = page
	activeMu.Unlock()
}

func getActiveTarget() (string, string, int) {
	activeMu.RLock()
	defer activeMu.RUnlock()

	return activeDeviceID, activeProfileID, activePage
}

// resolveKeyAction 找出某个按键绑定的动作。
//
// 优先用板子报的 page；配置里没这个页面时退回当前活动页。找不到就返回
// nil，调用方据此跳过（空按键是正常的，不该当成错误）。
func resolveKeyAction(page, index int) (map[string]any, error) {
	actionStoreMu.RLock()
	store := actionStore
	actionStoreMu.RUnlock()

	if store == nil {
		return nil, errors.New("配置尚未加载")
	}

	deviceID, profileID, _ := getActiveTarget()

	if deviceID == "" || profileID == "" {
		// 还没选定设备：从配置里挑第一个有页面的组合，保证按键仍可用
		deviceID, profileID = firstDeckTarget(store)
	}

	if deviceID == "" || profileID == "" {
		return nil, errors.New("没有可用的配置组")
	}

	decks := store.Decks()
	devices, _ := decks["devices"].(map[string]any)
	device, _ := devices[deviceID].(map[string]any)

	if device == nil {
		return nil, errors.New("设备不存在")
	}

	profiles, _ := device["profiles"].(map[string]any)
	profile, _ := profiles[profileID].(map[string]any)

	if profile == nil {
		return nil, errors.New("配置组不存在")
	}

	pages, _ := profile["pages"].([]any)

	if page < 0 || page >= len(pages) {
		return nil, nil
	}

	pageMap, _ := pages[page].(map[string]any)

	if pageMap == nil {
		return nil, nil
	}

	keys, _ := pageMap["keys"].([]any)

	for _, raw := range keys {
		key, _ := raw.(map[string]any)

		if key == nil {
			continue
		}

		if intField(key, "index", -1) != index {
			continue
		}

		action, _ := key["action"].(map[string]any)

		if action == nil || len(action) == 0 {
			return nil, nil
		}

		return action, nil
	}

	return nil, nil
}

// firstDeckTarget 返回配置里第一个带页面的设备/配置组。
func firstDeckTarget(store *Store) (string, string) {
	decks := store.Decks()
	devices, _ := decks["devices"].(map[string]any)

	for deviceID, rawDevice := range devices {
		device, _ := rawDevice.(map[string]any)

		if device == nil {
			continue
		}

		// 优先用设备自己的活动配置组
		activeProfile, _ := device["activeProfileId"].(string)
		profiles, _ := device["profiles"].(map[string]any)

		if activeProfile != "" {
			if _, ok := profiles[activeProfile]; ok {
				return deviceID, activeProfile
			}
		}

		for profileID := range profiles {
			return deviceID, profileID
		}
	}

	return "", ""
}

// 供 main 打印用
func logSerialSummary(logger *log.Logger) {
	logger.Printf("[serial] 常驻串口桥就绪：按键动作由本进程执行，关掉配置页面不影响")
}

// PushProfile 把常驻进程当前的配置组同步给板子：切页 0 并让板子重新拉布局。
// 具体布局由页面/配置决定，这里只负责让板子回到该配置组的第一页。
func (l *serialLink) PushProfile(profileID string) error {
	if l == nil {
		return nil
	}

	line := "{\"type\":\"page\",\"index\":0}\n"
	_, err := l.Write([]byte(line))

	return err
}
