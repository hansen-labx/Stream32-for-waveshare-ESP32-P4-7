// 常驻串口桥：外壳持有 COM 口并常驻在线。
//
// 为什么要把串口从前端搬到这里：原来页面用 Web Serial（navigator.serial）
// 直接开串口，页面一关连接就断，板子随即回到「等待桌面端」状态，按键全部
// 失效。用户要的是「配置页面只是配置，关掉也能用」，所以串口必须由这个
// 常驻进程持有。
//
// 职责划分：
//   - 这里：开串口、发 hello、收按键事件（press）、把动作交给 runAction 执行
//   - 页面：只做配置（读写 decks.json、下发布局/图片），通过 HTTP 调用
//
// 协议是行分隔的 JSON（\n 结尾），和 firmware 的 deck_protocol 一致。
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"time"

	"go.bug.st/serial"
)

const (
	// 板子的 hello 里 protocol 字段固定是 1，desktop 侧也按 1 发。
	serialProtocol = 1

	// 单行上限：扩展布局行最长 8180 字节，留一点余量。
	serialMaxLine = 8192

	// 断线后重连的退避：设备插拔、板子重启都会走到这里。
	serialReconnectDelay = 1500 * time.Millisecond
)

// hostHello 是桌面端发给板子的握手包，与 protocol.js 的 encodeHostHello 一致。
func hostHello() []byte {
	return []byte(`{"type":"hello","protocol":1,"features":["key-update"]}` + "\n")
}

// serialLink 是一个常驻的串口会话。
type serialLink struct {
	mu      sync.Mutex
	port    serial.Port
	portName string
	closed  bool

	// 板子握手成功后填上，供页面查询「连上了吗、是哪块板」。
	deviceID     string
	boardID      string
	firmwareVer  string
	connected    bool
	lastError    string

	writeMu sync.Mutex
	logger  *log.Logger
	events  *eventHub
}

func newSerialLink(logger *log.Logger, events *eventHub) *serialLink {
	return &serialLink{logger: logger, events: events}
}

// Status 返回给页面看的连接状态。
func (l *serialLink) Status() map[string]any {
	l.mu.Lock()
	defer l.mu.Unlock()

	return map[string]any{
		"connected":       l.connected,
		"port":            l.portName,
		"deviceId":        l.deviceID,
		"boardId":         l.boardID,
		"firmwareVersion": l.firmwareVer,
		"protocol":        serialProtocol,
		"error":           l.lastError,
	}
}

// Open 打开指定串口并启动读循环。已在同一端口打开时是空操作。
func (l *serialLink) Open(portName string) error {
	if strings.TrimSpace(portName) == "" {
		return errors.New("没有指定串口")
	}

	l.mu.Lock()

	if l.port != nil && l.portName == portName && !l.connected {
		// 正在重连，直接复用
		l.mu.Unlock()
		return nil
	}

	if l.port != nil {
		old := l.port
		l.port = nil
		l.connected = false
		l.mu.Unlock()
		_ = old.Close()
	} else {
		l.mu.Unlock()
	}

	mode := &serial.Mode{BaudRate: 115200}
	port, err := serial.Open(portName, mode)

	if err != nil {
		l.setError(fmt.Sprintf("打开 %s 失败: %v", portName, err))
		return fmt.Errorf("打开 %s 失败: %w", portName, err)
	}

	l.mu.Lock()
	l.port = port
	l.portName = portName
	l.closed = false
	l.lastError = ""
	l.mu.Unlock()

	// 握手：板子收到 hello 才会回 hello，并把按键事件推上来。
	// 首包可能因为板子仍在启动而落空，所以交给握手协程反复重试。
	l.startHandshake(portName)

	go l.readLoop(port, portName)

	l.logger.Printf("[serial] 已打开 %s，等待板子握手", portName)
	return nil
}

// startHandshake 周期性发送 hello，直到板子回应或链路被关闭。
//
// go.bug.st/serial 的 Read 没有超时，读循环会一直阻塞在 ReadString 上，
// 所以握手不能依赖读循环触发，必须自己重试。板子刚上电时第一次 hello
// 经常落到它还没起来的窗口里。
func (l *serialLink) startHandshake(portName string) {
	go func() {
		for attempt := 0; attempt < 40; attempt++ {
			// 第一包稍等，让板子的串口接收就绪
			time.Sleep(400 * time.Millisecond)

			l.mu.Lock()
			connected := l.connected
			closed := l.closed
			samePort := l.portName == portName
			l.mu.Unlock()

			if closed || !samePort {
				return
			}

			if connected {
				l.logger.Printf("[serial] 握手完成")
				return
			}

			if _, err := l.Write(hostHello()); err != nil {
				return
			}
		}

		l.logger.Printf("[serial] %s 多次握手未回应", portName)
	}()
}

// Close 主动断开（页面点「断开」时用）。
func (l *serialLink) Close() error {
	l.mu.Lock()
	port := l.port
	l.port = nil
	l.connected = false
	l.closed = true
	l.mu.Unlock()

	if port == nil {
		return nil
	}

	l.publishStatus()
	return port.Close()
}

// Write 往板子写一行数据（页面下发布局/图片时调用）。
func (l *serialLink) Write(data []byte) (int, error) {
	l.mu.Lock()
	port := l.port
	l.mu.Unlock()

	if port == nil {
		return 0, errors.New("串口未打开")
	}

	l.writeMu.Lock()
	defer l.writeMu.Unlock()

	// 记录下发类型但不打印全文：layout 可能很长，图片更是几 KB 的 base64。
	// 「页面切了配置组但屏幕没变」这类问题，靠这一行就能看出是页面没发、
	// 还是发了板子没执行。
	if l.logger != nil {
		preview := string(data)

		if len(preview) > 60 {
			preview = preview[:60] + "…"
		}

		l.logger.Printf("[serial] -> 板子 %d 字节: %s",
			len(data), strings.SplitN(preview, "\n", 2)[0])
	}

	return port.Write(data)
}

func (l *serialLink) setError(message string) {
	l.mu.Lock()
	l.lastError = message
	l.connected = false
	l.mu.Unlock()

	l.logger.Printf("[serial] %s", message)
	l.publishStatus()
}

func (l *serialLink) publishStatus() {
	if l.events == nil {
		return
	}

	l.events.publish("serial:status", l.Status())
}

// readLoop 持续读行并分发。串口断开时自动重连，让按键在无人值守时也能恢复。
func (l *serialLink) readLoop(port serial.Port, portName string) {
	reader := bufio.NewReaderSize(port, serialMaxLine)

	for {
		line, err := reader.ReadString('\n')

		if len(line) > 0 {
			l.handleLine(strings.TrimRight(line, "\r\n"))
		}

		if err != nil {
			if err == io.EOF {
				// 串口被关闭：主动 Close 就不重连了
				l.mu.Lock()
				closed := l.closed
				l.mu.Unlock()

				if closed {
					return
				}
			}

			l.setError("串口断开，正在重试")
			l.reconnect(portName)
			return
		}
	}
}

// reconnect 在后台持续尝试重开端口。
func (l *serialLink) reconnect(portName string) {
	go func() {
		for {
			l.mu.Lock()
			closed := l.closed
			l.mu.Unlock()

			if closed {
				return
			}

			time.Sleep(serialReconnectDelay)

			if err := l.Open(portName); err == nil {
				l.logger.Printf("[serial] %s 已重新连接", portName)
				return
			}
		}
	}()
}

// handleLine 处理板子上报的一行 JSON。
func (l *serialLink) handleLine(line string) {
	if strings.TrimSpace(line) == "" {
		return
	}

	var message map[string]any

	if err := json.Unmarshal([]byte(line), &message); err != nil {
		// 板子启动早期的调试输出也会出现在这里，不当成错误刷屏
		return
	}

	messageType, _ := message["type"].(string)

	// 除了按键按下，固件还会回 layout-ack / image-ack / page / clean 等
	// 确认消息。页面发完消息要等这些 ack 才算成功 —— 之前这里只处理了
	// hello/press/error，其余全部丢弃，于是页面永远等不到确认，报
	// "The device did not acknowledge in time."。
	//
	// 所以默认把每条消息都转给页面（事件名带原始类型），页面按类型分发。
	if l.events != nil && messageType != "hello" {
		l.events.publish("serial:message", message)
	}

	switch messageType {
	case "hello":
		l.onHello(message)
	case "press":
		l.onPress(message)
	case "error":
		code, _ := message["code"].(string)

		if code != "" && code != "invalid-json" {
			l.logger.Printf("[serial] 板子返回错误: %s", code)
		}
	}
}

func (l *serialLink) onHello(message map[string]any) {
	deviceID, _ := message["deviceId"].(string)
	boardID, _ := message["boardId"].(string)
	version, _ := message["firmwareVersion"].(string)

	l.mu.Lock()
	l.deviceID = deviceID
	l.boardID = boardID
	l.firmwareVer = version
	l.connected = true
	l.lastError = ""
	l.mu.Unlock()

	l.logger.Printf("[serial] 握手成功 deviceId=%s board=%s fw=%s", deviceID, boardID, version)
	l.publishStatus()

	// 握手后把板子当前页面告诉它一声，确保它停在配置里的那一页
	if l.events != nil {
		l.events.publish("serial:hello", message)
	}
}

func (l *serialLink) onPress(message map[string]any) {
	phase, _ := message["phase"].(string)

	// 只在按下时执行动作，抬起只用于界面高亮
	if phase != "down" {
		return
	}

	page := intField(message, "page", 0)
	index := intField(message, "index", 0)

	// 按键事件必须留痕：之前出过「按了没反应」，没有任何日志可查，
	// 只能靠猜。这一行让"收到没收到"一眼可见。
	l.logger.Printf("[serial] 按键按下 page=%d index=%d", page, index)

	if l.events != nil {
		l.events.publish("serial:press", map[string]any{
			"page":  page,
			"index": index,
			"phase": phase,
		})
	}

	// 真正执行动作：从配置里找到这个按键绑定的动作
	action, err := resolveKeyAction(page, index)

	if err != nil {
		l.logger.Printf("[serial] 解析动作失败 (page=%d index=%d): %v", page, index, err)
		return
	}

	if action == nil {
		l.logger.Printf("[serial] 该按键未绑定动作 (page=%d index=%d)", page, index)
		return
	}

	actionType, _ := action["type"].(string)

	if err := runAction(action, nil); err != nil {
		l.logger.Printf("[serial] 动作执行失败 type=%s (page=%d index=%d): %v",
			actionType, page, index, err)
		return
	}

	l.logger.Printf("[serial] 动作已执行 type=%s (page=%d index=%d)", actionType, page, index)
}
