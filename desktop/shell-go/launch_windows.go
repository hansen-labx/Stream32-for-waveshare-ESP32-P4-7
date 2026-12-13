//go:build windows

package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

// launchViaShell 交给系统 shell 解析启动命令。
//
// 什么时候用：目标不是一条确实存在的文件路径。典型情况是
//   - "%windir%\system32\notepad.exe"（环境变量已展开，但用户可能写成别名）
//   - "notepad"（PATH 里的命令）
//   - "chrome"（Windows 会到 App Paths 里找）
//   - 以 .lnk 结尾的快捷方式
// 这些 exec.Command 都处理不了，但 `cmd /c start` 可以。
func launchViaShell(target, extraArgs, cwd string) error {
	commandLine := target

	if strings.TrimSpace(extraArgs) != "" {
		commandLine += " " + extraArgs
	}

	// start 的第一个参数是窗口标题，必须给个空串，否则带引号的路径会被
	// 当成标题吞掉。
	cmd := exec.Command("cmd", "/c", "start", "", commandLine)

	if cwd != "" {
		cmd.Dir = cwd
	}

	// 不弹黑框
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动失败: %w", err)
	}

	// 不等待它结束：启动器自己退掉，目标程序继续运行。
	go func() { _ = cmd.Wait() }()

	return nil
}

var errShellLaunchUnavailable = errors.New("无法通过 shell 启动")
