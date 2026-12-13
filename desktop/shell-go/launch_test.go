package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// 用户从桌面快捷方式抄来的命令经常长这样，exec.Command 直接跑会失败：
//   %windir%\system32\notepad.exe          -> 环境变量没展开
//   "C:\Program Files\...\chrome.exe" --x  -> 引号+参数当成一个文件名
// 这两种都在真实使用中报过 "The system cannot find the path specified"
// 和 "file does not exist"，表现就是按了键没反应。
func TestSplitCommandLine(t *testing.T) {
	cases := []struct {
		input       string
		wantProgram string
		wantArgs    []string
	}{
		{
			input:       `"C:\Program Files\Google\Chrome\Application\chrome.exe" --incognito`,
			wantProgram: `C:\Program Files\Google\Chrome\Application\chrome.exe`,
			wantArgs:    []string{"--incognito"},
		},
		{
			input:       `"C:\Program Files\App\app.exe"`,
			wantProgram: `C:\Program Files\App\app.exe`,
		},
		{
			input:       "notepad",
			wantProgram: "notepad",
		},
		{
			// 引号没配对上也要能用，取掉引号当路径
			input:       `"C:\broken\path.exe`,
			wantProgram: `C:\broken\path.exe`,
		},
	}

	for _, testCase := range cases {
		program, args := splitCommandLine(testCase.input)

		if program != testCase.wantProgram {
			t.Fatalf("输入 %q -> 程序 %q，期望 %q",
				testCase.input, program, testCase.wantProgram)
		}

		if len(args) != len(testCase.wantArgs) {
			t.Fatalf("输入 %q -> 参数 %v，期望 %v",
				testCase.input, args, testCase.wantArgs)
		}

		for i := range args {
			if args[i] != testCase.wantArgs[i] {
				t.Fatalf("输入 %q -> 参数 %v，期望 %v",
					testCase.input, args, testCase.wantArgs)
			}
		}
	}
}

// 带环境变量的路径必须展开，否则永远找不到文件。
func TestLaunchAppExpandsEnvironment(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("只在 Windows 上验证 %windir% 展开")
	}

	if _, err := os.Stat(os.ExpandEnv(`%windir%\system32\cmd.exe`)); err != nil {
		t.Skipf("环境里没有 cmd.exe: %v", err)
	}

	program, _ := splitCommandLine(os.ExpandEnv(`%windir%\system32\cmd.exe`))

	if _, err := os.Stat(program); err != nil {
		t.Fatalf("环境变量展开后路径仍不存在: %s", program)
	}

	if err := launchApp(map[string]any{
		"command": `%windir%\system32\cmd.exe`,
		"args":    "/c exit",
	}); err != nil {
		t.Fatalf("展开环境变量后启动失败: %v", err)
	}
}

// 存在的文件必须被直接启动（走 exec.Command，不经过 shell）。
func TestLaunchAppRunsExistingPath(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("依赖 Windows 自带程序")
	}

	command := filepath.Join(os.Getenv("windir"), "system32", "cmd.exe")

	if _, err := os.Stat(command); err != nil {
		t.Skip("找不到 cmd.exe")
	}

	if err := launchApp(map[string]any{
		"command": command,
		"args":    "/c exit",
	}); err != nil {
		t.Fatalf("启动已存在的程序失败: %v", err)
	}
}
