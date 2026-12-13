package main

// 启动时自动连接板子，并在端口被占用时持续重试。
//
// 常驻串口的意义是「页面关掉也能用」，所以进程必须自己把板子连上。
//
// 关键：不能写死端口名（换台机器 COM6 可能变成 COM10），也不能写死某一颗
// 芯片的 VID —— 不同板子用的是不同 USB 桥（CH343 / CP210x / 原生 USB）。
//
// 正确做法是用板卡定义里的 usbFilters（board.json 已经维护了每个板子的
// VID/PID），据此在系统枚举出的端口里认出「这是我们支持的板子」。
//
// 选端口顺序：
//   1. board.json 里登记的 VID/PID 匹配到的端口
//   2. settings.json 里上次成功用过的端口（换机器时通常会失效，所以排后）
//   3. 都没有就等设备接入，绝不连无关端口

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// usbFilter 是 board.json 里的一条 USB 识别规则。
type usbFilter struct {
	VendorID  int `json:"usbVendorId"`
	ProductID int `json:"usbProductId"`
}

// boardUSBFilters 汇总所有已支持板子的 USB 识别规则。
func boardUSBFilters() []usbFilter {
	filters := []usbFilter{}

	root := boardsRoot()

	if root == "" {
		return filters
	}

	entries, err := os.ReadDir(root)

	if err != nil {
		return filters
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		data, readErr := os.ReadFile(filepath.Join(root, entry.Name(), "board.json"))

		if readErr != nil {
			continue
		}

		var manifest struct {
			USBFilters json.RawMessage `json:"usbFilters"`
		}

		if err := json.Unmarshal(data, &manifest); err != nil {
			continue
		}

		raw := manifest.USBFilters

		if len(raw) == 0 {
			continue
		}

		// usbFilters 有的是对象，有的是数组，两种都要吃。
		var single usbFilter

		if err := json.Unmarshal(raw, &single); err == nil {
			if single.VendorID != 0 {
				filters = append(filters, single)
			}

			continue
		}

		var list []usbFilter

		if err := json.Unmarshal(raw, &list); err == nil {
			for _, item := range list {
				if item.VendorID != 0 {
					filters = append(filters, item)
				}
			}
		}
	}

	return filters
}

// boardsRoot 找 board.json 所在目录。
//
// 分两种情况：源码目录（boards/<board>/board.json），以及安装后的
// 单文件形态 —— 后者没有 boards 目录，返回空，自动连接退回「按上次端口 /
// 等用户手动连接」。
func boardsRoot() string {
	candidates := []string{}

	if executable, err := os.Executable(); err == nil {
		dir := filepath.Dir(executable)
		candidates = append(candidates,
			filepath.Join(dir, "boards"),
			filepath.Join(dir, "..", "boards"),
			filepath.Join(dir, "..", "..", "boards"),
		)
	}

	candidates = append(candidates,
		"boards",
		filepath.Join("..", "boards"),
		filepath.Join("..", "..", "boards"),
	)

	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}

	return ""
}

// matchBoardPort 用板卡定义里的 VID/PID 认出板子端口，返回端口名。
func matchBoardPort(filters []usbFilter) string {
	if len(filters) == 0 {
		return ""
	}

	for _, raw := range listSerialPorts() {
		port, _ := raw.(map[string]any)

		if port == nil {
			continue
		}

		name, _ := port["portName"].(string)

		if name == "" {
			continue
		}

		vendor := intField(port, "vendorId", 0)
		product := intField(port, "productId", 0)

		for _, filter := range filters {
			if vendor == filter.VendorID && product == filter.ProductID {
				return name
			}
		}
	}

	return ""
}

// savedSerialPorts 读取页面写进 settings.json 的串口记录。
func (s *server) savedSerialPorts() []string {
	if s.store == nil {
		return nil
	}

	settings := s.store.Settings()
	devices, _ := settings["serialDevices"].([]any)

	ports := make([]string, 0, len(devices))

	for _, raw := range devices {
		entry, _ := raw.(map[string]any)

		if entry == nil {
			continue
		}

		name, _ := entry["portName"].(string)

		if name != "" {
			ports = append(ports, name)
		}
	}

	return ports
}

// autoConnectSerial 连接板子；打不开就周期性重试。
func (s *server) autoConnectSerial() {
	filters := boardUSBFilters()

	// 每次重试都重新枚举，这样插拔、换口、开机顺序变化都能自己恢复。
	go func() {
		attempt := 0

		for {
			candidates := []string{}

			// 优先：按板卡定义的 VID/PID 认出来的端口
			if matched := matchBoardPort(filters); matched != "" {
				candidates = append(candidates, matched)
			}

			// 其次：上次用过的端口（同一台机器的常见情况）
			for _, name := range s.savedSerialPorts() {
				if !containsString(candidates, name) {
					candidates = append(candidates, name)
				}
			}

			for _, name := range candidates {
				if err := s.link.Open(name); err == nil {
					s.logger.Printf("[serial] 自动连接 %s", name)
					return
				} else if attempt%5 == 0 {
					s.logger.Printf("[serial] 打开 %s 失败: %v（继续重试）", name, err)
				}
			}

			if len(candidates) == 0 && attempt%10 == 0 {
				s.logger.Printf("[serial] 暂未发现板子，等待接入")
			}

			attempt++

			if attempt < 10 {
				time.Sleep(700 * time.Millisecond)
			} else {
				time.Sleep(3 * time.Second)
			}
		}
	}()
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}

	return false
}
