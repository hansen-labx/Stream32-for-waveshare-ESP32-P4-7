//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

// Windows 托盘实现。
//
// 不引第三方托盘库，直接调 Shell_NotifyIcon。需要一个隐藏窗口来接收
// 托盘的回调消息，所以这里有一个最小的窗口过程。

var (
	procRegisterClass = user32.NewProc("RegisterClassExW")
	procCreateWindow  = user32.NewProc("CreateWindowExW")
	procDefWindowProc = user32.NewProc("DefWindowProcW")
	procGetMessage    = user32.NewProc("GetMessageW")
	procTranslateMsg  = user32.NewProc("TranslateMessage")
	procDispatchMsg   = user32.NewProc("DispatchMessageW")
	procDestroyWindow = user32.NewProc("DestroyWindow")
	procPostQuitMsg   = user32.NewProc("PostQuitMessage")
	procLoadImage     = user32.NewProc("LoadImageW")
	procCreatePopup   = user32.NewProc("CreatePopupMenu")
	procAppendMenu    = user32.NewProc("AppendMenuW")
	procTrackPopup    = user32.NewProc("TrackPopupMenu")
	procSetForeground = user32.NewProc("SetForegroundWindow")
	procDestroyMenu   = user32.NewProc("DestroyPopupMenu")
	procGetCursorPos  = user32.NewProc("GetCursorPos")

	procShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	procExtractIcon     = shell32.NewProc("ExtractIconW")

	procGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmCommand     = 0x0111
	wmApp         = 0x8000
	wmRButtonUp   = 0x0205
	wmLButtonDbl  = 0x0203
	nimAdd        = 0x00000000
	nimModify     = 0x00000001
	nimDelete     = 0x00000002
	nifMessage    = 0x00000001
	nifIcon       = 0x00000002
	nifTip        = 0x00000004
	mfString      = 0x00000000
	mfSeparator   = 0x00000800
	mfChecked     = 0x00000008
	tpmLeftAlign  = 0x0000
	tpmRightButton = 0x0002
	tpmReturnCmd  = 0x0100
	idiApplication = 32512
	imageIcon      = 1
	lrLoadFromFile = 0x00000010
)

type notifyIconData struct {
	size            uint32
	windowHandle    uintptr
	id              uint32
	flags           uint32
	callbackMessage uint32
	iconHandle      uintptr
	tip             [128]uint16
	state           uint32
	stateMask       uint32
	info            [256]uint16
	version         uint32
	infoTitle       [64]uint16
	infoFlags       uint32
	guidItem        [16]byte
	balloonIcon     uintptr
}

type wndClassEx struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   uintptr
	icon       uintptr
	cursor     uintptr
	background uintptr
	menuName   *uint16
	className  *uint16
	iconSmall  uintptr
}

type point struct {
	x int32
	y int32
}

type msgStruct struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

const (
	menuOpen      = 1001
	menuCopyAddr  = 1002
	menuAutoStart = 1003
	menuQuit      = 1004

	trayCallbackMessage = wmApp + 1
)

var (
	trayServer  *server
	trayHwnd    uintptr
	trayData    notifyIconData
	trayVisible bool
)

// trayLoop creates the hidden window and runs the message loop until the
// user picks Quit.
func trayLoop(s *server) {
	trayServer = s

	instance, _, _ := procGetModuleHandle.Call(0)
	className, _ := syscall.UTF16PtrFromString("Stream32TrayWindow")

	callback := syscall.NewCallback(windowProc)

	wc := wndClassEx{
		size:      uint32(unsafe.Sizeof(wndClassEx{})),
		wndProc:   callback,
		instance:  instance,
		className: className,
	}

	if result, _, err := procRegisterClass.Call(uintptr(unsafe.Pointer(&wc))); result == 0 {
		// Class already registered is harmless; anything else means the
		// tray cannot work, so say so instead of failing silently.
		s.logger.Printf("RegisterClassEx failed: %v", err)
	}

	title, _ := syscall.UTF16PtrFromString("Stream32")

	hwnd, _, err := procCreateWindow.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		0, 0, 0, 0, 0,
		0, 0, instance, 0,
	)

	if hwnd == 0 {
		s.logger.Printf("CreateWindowEx failed: %v (tray unavailable, running headless)", err)
		select {}
	}

	trayHwnd = hwnd
	addTrayIcon(s)

	// Message loop.
	var message msgStruct

	for {
		result, _, _ := procGetMessage.Call(
			uintptr(unsafe.Pointer(&message)), 0, 0, 0,
		)

		if int32(result) <= 0 {
			break
		}

		procTranslateMsg.Call(uintptr(unsafe.Pointer(&message)))
		procDispatchMsg.Call(uintptr(unsafe.Pointer(&message)))
	}
}

// addTrayIcon registers the icon with the shell and logs the outcome.
//
// Shell_NotifyIcon returns 0 on failure, which is easy to miss: the process
// keeps running and serving the page while no icon ever appears. Logging the
// result turns that into something diagnosable.
func addTrayIcon(s *server) {
	trayData = notifyIconData{
		windowHandle:    trayHwnd,
		id:              1,
		flags:           nifMessage | nifIcon | nifTip,
		callbackMessage: trayCallbackMessage,
		iconHandle:      loadAppIcon(s),
	}

	trayData.size = uint32(unsafe.Sizeof(trayData))

	tip, _ := syscall.UTF16FromString("Stream32 - double-click to open")
	copy(trayData.tip[:], tip)

	result, _, err := procShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&trayData)))

	if result == 0 {
		s.logger.Printf("Shell_NotifyIcon(NIM_ADD) failed: %v", err)
		trayVisible = false
		return
	}

	trayVisible = true
	s.logger.Printf("tray icon registered")
}

// loadAppIcon prefers icon.ico next to the executable and falls back to the
// generic application icon.
func loadAppIcon(s *server) uintptr {
	executable, err := os.Executable()

	if err == nil {
		iconPath := filepath.Join(filepath.Dir(executable), "icon.ico")

		if _, statErr := os.Stat(iconPath); statErr == nil {
			pathPtr, _ := syscall.UTF16PtrFromString(iconPath)

			handle, _, _ := procLoadImage.Call(
				0,
				uintptr(unsafe.Pointer(pathPtr)),
				imageIcon, 0, 0,
				lrLoadFromFile,
			)

			if handle != 0 {
				return handle
			}

			s.logger.Printf("could not load %s, using the default icon", iconPath)
		}
	}

	icon, _, _ := procLoadImage.Call(0, uintptr(idiApplication), imageIcon, 0, 0, 0)
	return icon
}

func windowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case trayCallbackMessage:
		switch lParam {
		case wmLButtonDbl:
			// 双击托盘 = 打开配置页
			if trayServer != nil {
				trayServer.openConfigPage()
			}
			return 0

		case wmRButtonUp:
			showTrayMenu(hwnd)
			return 0
		}

	case wmCommand:
		handleMenuCommand(uint16(wParam & 0xFFFF))
		return 0

	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0

	case wmDestroy:
		if trayVisible {
			procShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&trayData)))
			trayVisible = false
		}
		procPostQuitMsg.Call(0)
		return 0
	}

	result, _, _ := procDefWindowProc.Call(hwnd, uintptr(message), wParam, lParam)
	return result
}

func showTrayMenu(hwnd uintptr) {
	menu, _, _ := procCreatePopup.Call()

	appendMenuItem(menu, mfString, menuOpen, "打开配置")
	appendMenuItem(menu, mfString, menuCopyAddr, "复制配置地址")
	appendMenuItem(menu, mfSeparator, 0, "")

	flags := uintptr(mfString)

	if autoStartEnabled() {
		flags |= mfChecked
	}

	appendMenuItem(menu, flags, menuAutoStart, "开机启动")
	appendMenuItem(menu, mfSeparator, 0, "")
	appendMenuItem(menu, mfString, menuQuit, "退出")

	var cursor point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))

	// 不先置前台，菜单会在点击别处时关不掉
	procSetForeground.Call(hwnd)

	command, _, _ := procTrackPopup.Call(
		menu,
		tpmRightButton|tpmReturnCmd|tpmLeftAlign,
		uintptr(cursor.x),
		uintptr(cursor.y),
		0,
		hwnd,
		0,
	)

	procDestroyMenu.Call(menu)

	if command != 0 {
		handleMenuCommand(uint16(command))
	}
}

func appendMenuItem(menu, flags, id uintptr, text string) {
	label, _ := syscall.UTF16PtrFromString(text)
	procAppendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(label)))
}

func handleMenuCommand(id uint16) {
	switch id {
	case menuOpen:
		if trayServer != nil {
			trayServer.openConfigPage()
		}

	case menuCopyAddr:
		if trayServer != nil {
			copyToClipboard(trayServer.baseURL)
		}

	case menuAutoStart:
		_ = setAutoStart(!autoStartEnabled())

	case menuQuit:
		if trayHwnd != 0 {
			procDestroyWindow.Call(trayHwnd)
		}
		os.Exit(0)
	}
}

// copyToClipboard 用 clip 命令写剪贴板，避免再调一遍 Win32 剪贴板 API。
func copyToClipboard(text string) {
	cmd := exec.Command("cmd", "/c", "clip")
	stdin, err := cmd.StdinPipe()

	if err != nil {
		return
	}

	if err := cmd.Start(); err != nil {
		return
	}

	_, _ = stdin.Write([]byte(text))
	stdin.Close()
	_ = cmd.Wait()
}

// openConfigPage 打开配置页。
func (s *server) openConfigPage() {
	openURL(s.baseURL)
}

// 避免未使用告警：ExtractIcon 在部分环境下才用到
var _ = fmt.Sprint
var _ = procExtractIcon
