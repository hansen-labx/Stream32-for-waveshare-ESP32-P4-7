// 事件推送：把外壳产生的异步通知送到页面。
//
// 页面原本靠 Electron 的 ipcRenderer.on 接收这类消息（串口列表、焦点变化、
// 更新状态、Companion 状态等）。换成 HTTP 之后没有 IPC 了，这里用
// Server-Sent Events 补上同一套语义：页面订阅一次，外壳随时往下推。
//
// 用法：
//   const events = new EventSource(`${BASE}/events`);
//   events.addEventListener('serial:port-list', e => cb(JSON.parse(e.data)));
//
// 为什么用 SSE 而不是 WebSocket：消息是单向的（外壳 → 页面），SSE 就是
// 浏览器原生的单向推送，不需要额外依赖，断线还会自动重连。
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

// eventHub 维护所有已连接的页面，把事件广播给它们。
type eventHub struct {
	mu      sync.RWMutex
	clients map[chan event]struct{}
}

type event struct {
	name string
	data any
}

func newEventHub() *eventHub {
	return &eventHub{clients: map[chan event]struct{}{}}
}

// subscribe 注册一个新连接，返回接收通道与取消函数。
func (h *eventHub) subscribe() (chan event, func()) {
	channel := make(chan event, 64)

	h.mu.Lock()
	h.clients[channel] = struct{}{}
	h.mu.Unlock()

	cancel := func() {
		h.mu.Lock()
		if _, ok := h.clients[channel]; ok {
			delete(h.clients, channel)
			close(channel)
		}
		h.mu.Unlock()
	}

	return channel, cancel
}

// publish 广播一个事件。
//
// 用非阻塞发送：某个页面卡住时不能把整个外壳拖死，慢的客户端直接丢事件
// （页面会在下次轮询或重连时自行补齐状态）。
func (h *eventHub) publish(name string, data any) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for channel := range h.clients {
		select {
		case channel <- event{name: name, data: data}:
		default:
		}
	}
}

// handleEvents 是 /events 的入口，保持连接并持续写入 SSE 帧。
func (s *server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)

	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	// 页面是从本机加载的，但显式放开跨域能省掉一类调试麻烦
	w.Header().Set("Access-Control-Allow-Origin", "*")

	channel, cancel := s.events.subscribe()
	defer cancel()

	// 先发一个注释帧，让浏览器立刻认为连接已建立
	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	// 页面关闭或服务退出时结束
	closed := r.Context().Done()

	for {
		select {
		case <-closed:
			return

		case item, ok := <-channel:
			if !ok {
				return
			}

			encoded, err := json.Marshal(item.data)

			if err != nil {
				continue
			}

			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", item.name, encoded)
			flusher.Flush()
		}
	}
}
