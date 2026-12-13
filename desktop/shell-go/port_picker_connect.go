package main

// 串口选择页的提交处理：连接并记住这次选择。

import (
	"net/http"
	"strings"
)

func (s *server) handlePortPickerConnect(w http.ResponseWriter, r *http.Request) {
	if !isLoopbackRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/port-picker", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}

	portName := strings.TrimSpace(r.FormValue("port"))

	if portName == "" {
		http.Redirect(w, r, "/port-picker", http.StatusSeeOther)
		return
	}

	// 连接由常驻链路负责；失败也回到列表页，状态栏会显示原因。
	if s.link != nil {
		if err := s.link.Open(portName); err != nil {
			s.logger.Printf("[serial] 手动连接 %s 失败: %v", portName, err)
		} else {
			s.logger.Printf("[serial] 已按用户选择连接 %s", portName)
			s.rememberSerialPort(portName)
		}
	}

	http.Redirect(w, r, "/port-picker", http.StatusSeeOther)
}

// rememberSerialPort 把用户选的端口写进 settings.json，
// 下次启动优先连它。换机器时端口会变，所以选错了用户再选一次即可。
func (s *server) rememberSerialPort(portName string) {
	if s.store == nil {
		return
	}

	settings := s.store.readMap("settings.json")
	existing, _ := settings["serialDevices"].([]any)

	entries := make([]any, 0, len(existing)+1)

	// 同一个端口只保留一条，并放到最前面（下次启动先试它）
	entries = append(entries, map[string]any{"portName": portName})

	for _, raw := range existing {
		entry, _ := raw.(map[string]any)

		if entry == nil {
			continue
		}

		if name, _ := entry["portName"].(string); name == portName {
			continue
		}

		entries = append(entries, entry)
	}

	settings["serialDevices"] = entries

	if err := s.store.writeMap("settings.json", settings); err != nil {
		s.logger.Printf("[serial] 保存串口选择失败: %v", err)
	}
}
