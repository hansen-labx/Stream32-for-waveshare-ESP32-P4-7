package main

import (
	"encoding/json"
	"os"
	"testing"
)

// 端口识别必须通用：不能写死端口名（换机器 COM6 会变 COM10），
// 也不能只认某一颗 USB 桥。这里验证 board.json 里的 usbFilters
// 能被正确读出来。
func TestBoardUSBFilters(t *testing.T) {
	filters := boardUSBFilters()

	if len(filters) == 0 {
		t.Skip("没有 board.json 可读（安装形态），跳过")
	}

	// 至少要认出 CH343（Waveshare P4/ILI9341 都用它）
	foundCH343 := false

	for _, filter := range filters {
		if filter.VendorID == 6790 && filter.ProductID == 21971 {
			foundCH343 = true
			break
		}
	}

	if !foundCH343 {
		t.Fatalf("expected CH343 filter in board.json, got %v", filters)
	}

	// 应该有多种桥（原生 USB 12346/4097），说明没被写死成单一芯片
	hasNative := false

	for _, filter := range filters {
		if filter.VendorID == 12346 {
			hasNative = true
			break
		}
	}

	if !hasNative {
		t.Logf("注意：没有原生 USB 过滤器，可能是出板配置差异")
	}
}

// 验证 rememberedPort 的保存逻辑：新选的端口排在最前，且不重复。
func TestRememberSerialPortOrder(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "s32port")
	defer os.RemoveAll(tmp)
	t.Setenv("APPDATA", tmp)

	store, err := NewStore()
	if err != nil {
		t.Fatal(err)
	}

	srv := &server{store: store}

	srv.rememberSerialPort("COM6")
	srv.rememberSerialPort("COM10")

	settings := store.Settings()
	devices, _ := settings["serialDevices"].([]any)

	if len(devices) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(devices))
	}

	first, _ := devices[0].(map[string]any)

	if first["portName"] != "COM10" {
		t.Fatalf("newest port should be first, got %v", first["portName"])
	}

	// 再选一次 COM6，应该被提到最前而不是重复
	srv.rememberSerialPort("COM6")

	settings = store.Settings()
	devices, _ = settings["serialDevices"].([]any)

	if len(devices) != 2 {
		t.Fatalf("expected no duplicates, got %d entries", len(devices))
	}

	first, _ = devices[0].(map[string]any)

	if first["portName"] != "COM6" {
		t.Fatalf("reselect should move to front, got %v", first["portName"])
	}

	// 内容仍是合法 JSON
	if _, err := json.Marshal(settings); err != nil {
		t.Fatalf("settings must stay serializable: %v", err)
	}
}
