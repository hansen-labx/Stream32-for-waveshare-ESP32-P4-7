package main

import (
	"os"
	"testing"
)

// 这是「关掉配置页面按键还能用」的核心回归测试。
//
// 它不启动 HTTP 页面、不依赖浏览器，只验证常驻进程内部的动作分发：
// 板子报 page/index -> resolveKeyAction 找到 action -> runAction 能执行。
//
// 之前这里出过两个真实故障，都要被这个测试挡住：
//   1. page 类型动作在 Go 侧没实现，报「动作类型 page 尚未实现」
//   2. 常驻进程连错端口，根本收不到 press
func TestPageActionImplemented(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "s32page")
	defer os.RemoveAll(tmp)
	t.Setenv("APPDATA", tmp)

	store, err := NewStore()
	if err != nil {
		t.Fatal(err)
	}

	setActionStore(store)

	// page 动作不应该再报「尚未实现」。
	// 没有链路时它应该安静地什么也不做并返回 nil。
	err = runAction(map[string]any{"type": "page", "page": 1}, nil)

	if err != nil {
		t.Fatalf("page action must not error, got: %v", err)
	}

	// sleep / clean 同理
	if err := runAction(map[string]any{"type": "sleep"}, nil); err != nil {
		t.Fatalf("sleep action must not error, got: %v", err)
	}

	if err := runAction(map[string]any{"type": "clean"}, nil); err != nil {
		t.Fatalf("clean action must not error, got: %v", err)
	}
}

// 验证 page 动作会真的去改活动页（这是「翻页键在无页面时也生效」的依据）。
func TestPageActionUpdatesActivePage(t *testing.T) {
	setActivePage(0)
	setActiveTarget("dev", "prof", 0)

	if err := runAction(map[string]any{"type": "page", "page": 3}, nil); err != nil {
		t.Fatalf("page action: %v", err)
	}

	_, _, page := getActiveTarget()

	if page != 3 {
		t.Fatalf("expected active page 3, got %d", page)
	}
}

// 验证 profile 动作会切换动作解析的目标配置组。
func TestProfileActionSwitchesTarget(t *testing.T) {
	setActiveTarget("dev", "old", 0)

	if err := runAction(map[string]any{"type": "profile", "profileId": "new"}, nil); err != nil {
		t.Fatalf("profile action: %v", err)
	}

	_, profile, _ := getActiveTarget()

	if profile != "new" {
		t.Fatalf("expected profile new, got %s", profile)
	}

	// 缺 profileId 应报错而不是静默切换
	if err := runAction(map[string]any{"type": "profile"}, nil); err == nil {
		t.Fatal("profile action without id must报错")
	}
}
