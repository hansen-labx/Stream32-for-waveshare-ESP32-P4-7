package main

import (
	"os"
	"reflect"
	"testing"
)

// 常驻串口的意义：关掉配置页面后，按键动作仍能被解析并执行。
// 这里直接验证「板子报 page/index -> 从 decks.json 找到 action」这条链路，
// 不依赖页面、不依赖串口。
func TestResolveKeyAction(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "s32action")
	defer os.RemoveAll(tmp)
	t.Setenv("APPDATA", tmp)

	store, err := NewStore()
	if err != nil {
		t.Fatal(err)
	}

	deviceID := "aabbccddeeff"

	if _, err := store.RegisterDevice(deviceID, "waveshare-esp32-p4-wifi6-touch-lcd-7b", "Board"); err != nil {
		t.Fatal(err)
	}

	// 建立一个带按键动作的页面
	profile, err := store.SaveProfile(deviceID, "default", map[string]any{
		"name": "Default",
		"pages": []any{
			map[string]any{
				"name": "Home",
				"rows": 2,
				"cols": 2,
				"keys": []any{
					map[string]any{
						"index":  0,
						"label":  "copy",
						"action": map[string]any{"type": "hotkey", "key": "C", "ctrl": true},
					},
					map[string]any{
						"index": 1,
						"label": "empty",
					},
				},
			},
		},
	})

	if err != nil {
		t.Fatalf("save profile: %v", err)
	}

	_ = profile

	// 注入 store，模拟常驻进程启动
	setActionStore(store)
	setActiveTarget(deviceID, "default", 0)

	action, err := resolveKeyAction(0, 0)

	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	if action == nil {
		t.Fatal("expected an action for key 0")
	}

	if action["type"] != "hotkey" || action["key"] != "C" || action["ctrl"] != true {
		t.Fatalf("wrong action: %v", action)
	}

	// 没绑动作的按键返回 nil，而不是报错
	empty, err := resolveKeyAction(0, 1)

	if err != nil {
		t.Fatalf("resolve empty: %v", err)
	}

	if empty != nil {
		t.Fatalf("expected nil for empty key, got %v", empty)
	}

	// 越界索引不应崩溃
	out, err := resolveKeyAction(0, 99)

	if err != nil {
		t.Fatalf("resolve out of range: %v", err)
	}

	if out != nil {
		t.Fatalf("expected nil for out-of-range key, got %v", out)
	}

	// 未选定目标时自动挑一个可用配置组，保证按键仍能工作
	setActiveTarget("", "", 0)

	fallback, err := resolveKeyAction(0, 0)

	if err != nil {
		t.Fatalf("resolve fallback: %v", err)
	}

	if !reflect.DeepEqual(fallback, action) {
		t.Fatalf("fallback resolved a different action: %v", fallback)
	}
}
