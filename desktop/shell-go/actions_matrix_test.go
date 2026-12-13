package main

import (
	"os"
	"testing"
)

// 全面排查动作执行：页面能配的每一种动作都要能真正跑起来或给出明确错误。
//
// 这张表就是「动作编辑器有哪些类型」的镜像。新增类型时必须同步加到这里，
// 否则新动作会悄悄退化成「尚未实现」而没人发现。
func TestEveryActionTypeDispatches(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "s32_matrix")
	defer os.RemoveAll(tmp)
	t.Setenv("APPDATA", tmp)

	store, err := NewStore()

	if err != nil {
		t.Fatal(err)
	}

	setActionStore(store)
	setActiveTarget("dev", "prof", 0)

	// 只验证「能分发到位」的类型。真正会弹窗口/发按键的动作在测试里
	// 不好断言副作用，但至少不能抛「尚未实现」或空指针。
	cases := []struct {
		name   string
		action map[string]any
	}{
		{"none", map[string]any{"type": "none"}},
		{"empty-type", map[string]any{}},
		{"hotkey-ctrl", map[string]any{"type": "hotkey", "key": "C", "ctrl": true}},
		{"hotkey-multi", map[string]any{"type": "hotkey", "key": "A", "ctrl": true, "shift": true}},
		{"hotkey-meta", map[string]any{"type": "hotkey", "key": "L", "meta": true}},
		{"hotkey-fkey", map[string]any{"type": "hotkey", "key": "F5"}},
		{"text", map[string]any{"type": "text", "text": "hello"}},
		{"text-cjk", map[string]any{"type": "text", "text": "中文测试"}},
		{"mouse-click", map[string]any{"type": "mouse", "operation": "click", "button": "left", "clicks": 1}},
		{"mouse-double", map[string]any{"type": "mouse", "operation": "click", "button": "left", "clicks": 2}},
		{"mouse-right", map[string]any{"type": "mouse", "operation": "click", "button": "right"}},
		{"mouse-middle", map[string]any{"type": "mouse", "operation": "click", "button": "middle"}},
		{"mouse-abs", map[string]any{"type": "mouse", "operation": "move-absolute", "x": 100, "y": 100}},
		{"mouse-rel", map[string]any{"type": "mouse", "operation": "move-relative", "x": 10, "y": -10}},
		{"mouse-scroll-up", map[string]any{"type": "mouse", "operation": "scroll", "direction": "up"}},
		{"mouse-scroll-down", map[string]any{"type": "mouse", "operation": "scroll", "direction": "down"}},
		{"media-play", map[string]any{"type": "media", "command": "play-pause"}},
		{"media-next", map[string]any{"type": "media", "command": "next"}},
		{"media-prev", map[string]any{"type": "media", "command": "previous"}},
		{"media-mute", map[string]any{"type": "media", "command": "mute"}},
		{"media-volup", map[string]any{"type": "media", "command": "volume-up"}},
		{"media-voldown", map[string]any{"type": "media", "command": "volume-down"}},
		{"audio-mute", map[string]any{"type": "audio", "operation": "mute", "state": true}},
		{"audio-volup", map[string]any{"type": "audio", "operation": "volume-up"}},
		{"audio-voldown", map[string]any{"type": "audio", "operation": "volume-down"}},
		{"page", map[string]any{"type": "page", "page": 1}},
		{"sleep", map[string]any{"type": "sleep"}},
		{"clean", map[string]any{"type": "clean"}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := runAction(testCase.action, nil)

			if err != nil {
				t.Fatalf("action %s must dispatch cleanly, got: %v",
					testCase.name, err)
			}
		})
	}
}

// 缺字段的动作要给出明确错误，不能崩，也不能假装成功。
func TestActionValidationErrors(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "s32_validation")
	defer os.RemoveAll(tmp)
	t.Setenv("APPDATA", tmp)

	cases := []struct {
		name   string
		action map[string]any
	}{
		{"nil", nil},
		{"url-empty", map[string]any{"type": "url", "url": ""}},
		{"hotkey-no-key", map[string]any{"type": "hotkey"}},
		{"media-unknown", map[string]any{"type": "media", "command": "bogus"}},
		{"audio-unknown", map[string]any{"type": "audio", "operation": "bogus"}},
		{"mouse-unknown", map[string]any{"type": "mouse", "operation": "bogus"}},
		{"profile-no-id", map[string]any{"type": "profile"}},
		{"unknown-type", map[string]any{"type": "nonsense"}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := runAction(testCase.action, nil); err == nil {
				t.Fatalf("action %s should report an error", testCase.name)
			}
		})
	}
}
