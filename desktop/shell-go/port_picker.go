package main

// 串口选择页：托盘「选择串口」打开的就是这一页。
//
// 为什么用网页而不是托盘子菜单：systray 不支持动态子菜单，而端口在不同
// 机器上数量、名字都不一样（COM6 / COM10 / usbserial-1420 ...）。用一页
// 简单的列表页最通用：列出系统当前所有端口，用户点一个就连上。
//
// 选完之后的选择会写进 settings.json，下次启动自动连它。

import (
	"fmt"
	"net/http"
	"strings"
)

func (s *server) handlePortPicker(w http.ResponseWriter, r *http.Request) {
	// 只允许本机访问：这一页会改变串口连接。
	if !isLoopbackRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	status := map[string]any{}

	if s.link != nil {
		status = s.link.Status()
	}

	ports := listSerialPorts()

	w.Header().Set("content-type", "text/html; charset=utf-8")
	w.Header().Set("cache-control", "no-store")
	fmt.Fprintf(w, portPickerHTML, renderPortRows(ports, status), renderStatusLine(status))
}

// renderStatusLine 显示当前连接状态。
func renderStatusLine(status map[string]any) string {
	if connected, _ := status["connected"].(bool); connected {
		port, _ := status["port"].(string)
		version, _ := status["firmwareVersion"].(string)
		board, _ := status["boardId"].(string)

		return fmt.Sprintf(
			`<p class="ok">已连接 %s · %s · 固件 %s</p>`,
			esc(port), esc(board), esc(version),
		)
	}

	message, _ := status["error"].(string)

	if message == "" {
		message = "尚未连接板子"
	}

	return fmt.Sprintf(`<p class="err">%s</p>`, esc(message))
}

// renderPortRows 生成端口列表。认出的板子会标注出来。
func renderPortRows(ports []any, status map[string]any) string {
	if len(ports) == 0 {
		return `<p class="err">没有检测到任何串口。请检查 USB 线，或换一根支持数据传输的线。</p>`
	}

	filters := boardUSBFilters()
	current, _ := status["port"].(string)

	var builder strings.Builder

	for _, raw := range ports {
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
		instance, _ := port["deviceInstanceId"].(string)

		recognised := false

		for _, filter := range filters {
			if vendor == filter.VendorID && product == filter.ProductID {
				recognised = true
				break
			}
		}

		// 认不出来也允许选 —— 用户可能换了板子或换了 USB 桥，
		// 只要他能指认自己的口就行。
		badge := ""

		if recognised {
			badge = `<span class="badge good">识别为板子</span>`
		}

		if name == current {
			badge += `<span class="badge now">当前连接</span>`
		}

		fmt.Fprintf(&builder, `
      <li>
        <div class="row">
          <div>
            <strong>%s</strong> %s
            <div class="id">%s</div>
          </div>
          <form method="post" action="/port-picker/connect">
            <input type="hidden" name="port" value="%s">
            <button type="submit">连接</button>
          </form>
        </div>
      </li>`, esc(name), badge, esc(instance), esc(name))
	}

	return builder.String()
}

func isLoopbackRequest(r *http.Request) bool {
	host := r.RemoteAddr

	return strings.HasPrefix(host, "127.0.0.1:") ||
		strings.HasPrefix(host, "[::1]:")
}

func esc(value string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
	)

	return replacer.Replace(value)
}

const portPickerHTML = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<title>选择串口 · Stream32</title>
<style>
  :root { color-scheme: dark; }
  body {
    margin: 0; padding: 32px 24px; background: #0b1116; color: #e8eef2;
    font: 15px/1.6 "Segoe UI", "Microsoft YaHei", system-ui, sans-serif;
  }
  main { max-width: 720px; margin: 0 auto; }
  h1 { font-size: 20px; margin: 0 0 6px; }
  .sub { color: #8fa3ad; margin: 0 0 20px; font-size: 13px; }
  .ok { color: #4ade80; background: #10231a; border: 1px solid #1f4d33;
        padding: 10px 14px; border-radius: 8px; margin: 0 0 18px; }
  .err { color: #fca5a5; background: #2a1618; border: 1px solid #5b2427;
         padding: 10px 14px; border-radius: 8px; margin: 0 0 18px; }
  ul { list-style: none; padding: 0; margin: 0; }
  li { background: #111a20; border: 1px solid #1e2b34; border-radius: 10px;
       margin-bottom: 10px; }
  .row { display: flex; align-items: center; justify-content: space-between;
         gap: 16px; padding: 14px 16px; }
  .id { color: #6b8290; font-size: 12px; margin-top: 2px; word-break: break-all; }
  .badge { font-size: 11px; padding: 2px 8px; border-radius: 999px;
           margin-left: 8px; vertical-align: middle; }
  .badge.good { background: #12331f; color: #6ee7a0; }
  .badge.now { background: #1b2b3a; color: #7dd3fc; }
  button { background: #1f6feb; color: #fff; border: 0; border-radius: 7px;
           padding: 8px 18px; font-size: 14px; cursor: pointer; }
  button:hover { background: #2b7ff5; }
  .tip { color: #6b8290; font-size: 12px; margin-top: 18px; }
</style>
</head>
<body>
<main>
  <h1>选择串口</h1>
  <p class="sub">选中板子所在的串口后，串口由后台常驻进程持有，关掉页面也能用。</p>
  %s
  <ul>%s</ul>
  <p class="tip">换机器、换 USB 口后端口号会变（比如 COM6 变 COM10），重新在这里选一次即可。</p>
</main>
</body>
</html>`
