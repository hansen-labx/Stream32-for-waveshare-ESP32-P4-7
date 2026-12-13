//go:build !windows

package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// launchViaShell 在类 Unix 上通过 shell 解析启动命令，
// 这样 PATH 里的命令、带空格的路径、带参数的写法都能用。
func launchViaShell(target, extraArgs, cwd string) error {
	commandLine := target

	if strings.TrimSpace(extraArgs) != "" {
		commandLine += " " + extraArgs
	}

	cmd := exec.Command("sh", "-c", commandLine)

	if cwd != "" {
		cmd.Dir = cwd
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动失败: %w", err)
	}

	go func() { _ = cmd.Wait() }()

	return nil
}

var errShellLaunchUnavailable = errors.New("无法通过 shell 启动")
