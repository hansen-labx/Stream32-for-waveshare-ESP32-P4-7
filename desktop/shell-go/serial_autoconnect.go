package main

// 启动时自动连接板子。
//
// 常驻串口的意义就是「页面关掉也能用」，所以进程启动后应当自己把板子连上，
// 而不是等用户在页面上点连接。选端口的顺序：
//   1. settings.json 里上次用过的 serialDevices[].portName
//   2. 系统里第一个 VID 6790（CH343）的端口，也就是本板的 USB 桥
//   3. 放弃，等用户手动连接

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

// autoConnectSerial 依次尝试可用端口，连上一个就停。
func (s *server) autoConnectSerial() {
	candidates := s.savedSerialPorts()

	// 板子的 USB 桥是 CH343（VID 0x1a86 / PID 0x55d3）。把识别到的端口
	// 补到候选列表后面，这样换了 USB 口也能自动连上。
	for _, raw := range listSerialPorts() {
		port, _ := raw.(map[string]any)

		if port == nil {
			continue
		}

		name, _ := port["portName"].(string)

		if name == "" {
			continue
		}

		if !containsString(candidates, name) {
			candidates = append(candidates, name)
		}
	}

	for _, name := range candidates {
		if err := s.link.Open(name); err == nil {
			s.logger.Printf("[serial] 启动自动连接 %s", name)
			return
		}
	}

	s.logger.Printf("[serial] 没有可用串口，等待页面手动连接")
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}

	return false
}
