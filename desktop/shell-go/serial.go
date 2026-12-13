// 串口桥接：让页面用 Web Serial 直接和板子通信。
//
// 为什么不用外壳转发串口数据：浏览器原生支持 Web Serial，页面里的
// navigator.serial.requestPort() 就能直接打开 COM 口。外壳只负责
// 「把端口列表告诉页面」这一件事，数据通路完全不经过它。
//
// 这一层存在的原因是页面沿用了 Electron 时代的交互：
//   1. 页面调 selectSerialPort(requestId, '') 发起「请列出端口」
//   2. 外壳通过 serial:port-list 事件把列表推回去
//   3. 页面显示列表，用户选一个
//   4. 页面调 selectSerialPort(requestId, portId) 确认选择
//
// 在 Electron 里第 1 步会阻塞等用户选完；HTTP 是请求-响应模型没法阻塞，
// 所以拆成两次调用 + 一次事件推送。页面的调用方式因此不需要改。
package main

import (
	"errors"
	"strings"
	"sync"
)

// serialBridge 记录进行中的端口选择请求。
type serialBridge struct {
	mu       sync.Mutex
	pending  map[string]bool
	selected map[string]string
}

func newSerialBridge() *serialBridge {
	return &serialBridge{
		pending:  map[string]bool{},
		selected: map[string]string{},
	}
}

// begin 记录一次「请列端口」请求，并返回当前可用端口。
func (b *serialBridge) begin(requestID string) []any {
	ports := listSerialPorts()

	b.mu.Lock()
	b.pending[requestID] = true
	delete(b.selected, requestID)
	b.mu.Unlock()

	return ports
}

// complete 记录用户的选择。空字符串表示取消。
//
// 返回值与旧接口一致：选择成功返回 true，请求已过期返回 false。
func (b *serialBridge) complete(requestID, portID string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.pending[requestID] {
		return false
	}

	if strings.TrimSpace(portID) == "" {
		// 取消：清掉请求即可，不需要记录选择
		delete(b.pending, requestID)
		delete(b.selected, requestID)
		return true
	}

	b.selected[requestID] = portID
	delete(b.pending, requestID)
	return true
}

// chosen 取出某次请求最终选定的端口。
func (b *serialBridge) chosen(requestID string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	portID, ok := b.selected[requestID]

	if !ok {
		return "", errors.New("还没有选定串口")
	}

	delete(b.selected, requestID)
	return portID, nil
}
