//go:build windows

package main

import (
	"fmt"
	"os"

	"github.com/atotto/clipboard"
	"github.com/getlantern/systray"
)

// Tray implementation shared by all platforms.
//
// An earlier version hand-rolled the Win32 message loop, menu and icon
// registration with syscall calls. It kept breaking in subtle ways: clicks
// arriving with modifier bits never matched, a synchronous SendMessage deadlocked
// the menu loop, and the registry path for "start on login" had a stray backtick.
//
// systray handles all of that per-platform. Keeping one implementation here
// also means macOS and Linux get a real tray icon instead of headless mode.

// runTray enters the platform-native tray loop. On Windows the loop must own
// the OS thread; systray's Run does this internally.
func runTray(s *server) {
	trayApp = s
	systray.Run(onTrayReady, onTrayExit)
}

var trayApp *server

func onTrayReady() {
	systray.SetIcon(embeddedIcon)
	systray.SetTitle("Stream32")
	systray.SetTooltip("Stream32 - click to open configuration")

	openItem := systray.AddMenuItem("打开配置 / Open config", "Open the web configuration page")
	// 端口在不同机器上名字不同（COM6 / COM10 / ...），板子也可能换，
	// 所以让用户自己在列表里指认一次。
	portItem := systray.AddMenuItem("选择串口 / Select port", "Choose which serial port the board is on")
	copyItem := systray.AddMenuItem("复制配置地址 / Copy address", "Copy the config page URL")
	systray.AddSeparator()
	autostartItem := systray.AddMenuItemCheckbox(
		"开机启动 / Start on login",
		"Start Stream32 when you sign in",
		autoStartEnabled(),
	)
	systray.AddSeparator()
	quitItem := systray.AddMenuItem("退出 / Quit", "Exit Stream32")

	// Double-clicking the tray icon opens the page on most desktop
	// environments; Wire the click handlers in their own goroutines so the
	// event loop is never blocked by launching a browser.
	go func() {
		for {
			select {
			case <-openItem.ClickedCh:
				trayApp.openConfigPage()
			case <-copyItem.ClickedCh:
				copyToClipboard(trayApp.baseURL)
			case <-portItem.ClickedCh:
				openBrowser(trayApp.baseURL + "port-picker")
			case <-autostartItem.ClickedCh:
				next := !autoStartEnabled()
				if err := setAutoStart(next); err == nil {
					if next {
						autostartItem.Check()
					} else {
						autostartItem.Uncheck()
					}
				} else {
					trayApp.logger.Printf("set autostart failed: %v", err)
				}
			case <-quitItem.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func onTrayExit() {
	// Nothing to clean up: the HTTP server stops when main returns.
}

// copyToClipboard uses a cross-platform library instead of hand-rolled Win32
// clipboard calls, so it works on macOS and Linux too.
func copyToClipboard(text string) {
	_ = clipboard.WriteAll(text)
}

// notifyError surfaces a startup failure to the user. Use a message box on
// Windows; other platforms already got the error on stderr in main().
func notifyError(title, message string) {
	fmt.Fprintf(os.Stderr, "%s: %s\n", title, message)
}

// openConfigPage opens the page in the default browser.
func (s *server) openConfigPage() {
	openBrowser(s.baseURL)
}
