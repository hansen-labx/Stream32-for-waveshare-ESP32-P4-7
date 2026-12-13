// Package main 的构建脚本：把配置页复制进来，再交叉编译三平台产物。
//
// 用法（在 desktop/shell-go 下）：
//   go run ./tools build          编译当前平台
//   go run ./tools all            交叉编译三平台
//   go run ./tools clean          清理产物
//
// 配置页不手工维护副本：每次构建都从 desktop/src/renderer 重新复制，
// 保证 exe 里嵌的永远是最新的页面。
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

type target struct {
	goos   string
	goarch string
	name   string
	gui    bool
}

var targets = []target{
	{goos: "windows", goarch: "amd64", name: "Stream32-windows-x64.exe", gui: true},
	{goos: "darwin", goarch: "amd64", name: "Stream32-macos-x64", gui: false},
	{goos: "darwin", goarch: "arm64", name: "Stream32-macos-arm64", gui: false},
	{goos: "linux", goarch: "amd64", name: "Stream32-linux-x64", gui: false},
}

func main() {
	action := "build"

	if len(os.Args) > 1 {
		action = os.Args[1]
	}

	switch action {
	case "clean":
		clean()
	case "all":
		buildBundle()
		stageWeb()
		for _, item := range targets {
			build(item)
		}
	case "build":
		buildBundle()
		stageWeb()
		build(currentTarget())
	default:
		fmt.Fprintf(os.Stderr, "unknown action %q (use build / all / clean)\n", action)
		os.Exit(2)
	}
}

func currentTarget() target {
	for _, item := range targets {
		if item.goos == runtime.GOOS && item.goarch == runtime.GOARCH {
			return item
		}
	}

	name := "Stream32"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}

	return target{goos: runtime.GOOS, goarch: runtime.GOARCH, name: name, gui: runtime.GOOS == "windows"}
}

// buildBundle regenerates renderer.bundle.js from renderer.js.
//
// The config page loads the bundle, not the individual source files. If the
// bundle is stale, edits to renderer.js never reach the app - and worse, the
// old bundle can reference DOM nodes that were removed from index.html,
// throwing on startup and killing every event listener (including the serial
// port button). Always rebuild it before staging the web directory.
func buildBundle() {
	// Prefer an explicit NODE path (set by local build scripts where node is
	// not on PATH); fall back to PATH, which is what CI has.
	node := os.Getenv("NODE")

	if node == "" {
		found, err := exec.LookPath("node")

		if err != nil {
			fail("node not found on PATH or NODE; cannot build renderer bundle")
		}

		node = found
	}

	// Paths here are relative to command.Dir, which is the desktop/ folder.
	esbuild := filepath.Join("node_modules", "esbuild", "bin", "esbuild")

	if _, err := os.Stat(filepath.Join("..", esbuild)); err != nil {
		fail("esbuild not found at " + filepath.Join("..", esbuild))
	}

	command := exec.Command(node, esbuild,
		"src/renderer/renderer.js",
		"--bundle",
		"--platform=browser",
		"--format=iife",
		"--target=chrome142",
		"--outfile=src/renderer/renderer.bundle.js",
	)
	command.Dir = ".."
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	if err := command.Run(); err != nil {
		fail("build renderer bundle: " + err.Error())
	}
}

// stageWeb 把配置页复制到 web/ 下，go:embed 才能把它打进可执行文件。
func stageWeb() {
	source := filepath.Join("..", "src", "renderer")
	destination := "web"

	if _, err := os.Stat(source); err != nil {
		fail("config page not found at " + source)
	}

	_ = os.RemoveAll(destination)

	if err := copyTree(source, destination); err != nil {
		fail("copy config page: " + err.Error())
	}

	fmt.Printf("staged config page from %s\n", source)
}

func copyTree(from, to string) error {
	return filepath.Walk(from, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relative, err := filepath.Rel(from, path)

		if err != nil {
			return err
		}

		targetPath := filepath.Join(to, relative)

		if info.IsDir() {
			return os.MkdirAll(targetPath, 0o755)
		}

		data, err := os.ReadFile(path)

		if err != nil {
			return err
		}

		return os.WriteFile(targetPath, data, 0o644)
	})
}

func build(item target) {
	_ = os.MkdirAll("dist", 0o755)

	output := filepath.Join("dist", item.name)
	ldflags := "-s -w"

	if item.gui {
		// -H=windowsgui 让双击时不弹黑色控制台窗口
		ldflags += " -H=windowsgui"
	}

	command := exec.Command("go", "build", "-trimpath", "-ldflags", ldflags, "-o", output, ".")

	// The Windows tray uses systray, which wraps native Win32 calls and needs
	// cgo enabled. macOS/Linux run headless (tray_unix.go) and stay pure Go,
	// so they can be cross-compiled without a platform toolchain.
	cgo := "0"
	if item.goos == "windows" {
		cgo = "1"
	}
	command.Env = append(os.Environ(),
		"GOOS="+item.goos,
		"GOARCH="+item.goarch,
		"CGO_ENABLED="+cgo,
	)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	if err := command.Run(); err != nil {
		fail(fmt.Sprintf("build %s/%s: %v", item.goos, item.goarch, err))
	}

	if info, err := os.Stat(output); err == nil {
		fmt.Printf("  %-28s %s/%s  %.2f MB\n",
			item.name, item.goos, item.goarch, float64(info.Size())/(1<<20))
	}
}

func clean() {
	_ = os.RemoveAll("dist")
	_ = os.RemoveAll("web")
	fmt.Println("cleaned dist/ and web/")
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, "error: "+message)
	os.Exit(1)
}
