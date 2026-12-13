package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// 双向契约核对：
//   A) 页面声明的每个方法（api-bridge.js 的 METHODS），dispatch.go 必须实现
//   B) 页面代码里实际调用的每个 api.xxx，api-bridge.js 必须声明
//
// 第二条就是这次漏掉的那类问题：后端加了 applyTarget，桥接层没注册，
// 页面调用直接 TypeError。只验后端接口是发现不了的。
func TestPageCallsAreAllBridged(t *testing.T) {
	rendererDir := "../src/renderer"

	entries, err := os.ReadDir(rendererDir)

	if err != nil {
		t.Skipf("找不到渲染层源码目录: %v", err)
	}

	// 1. 桥接层声明的方法
	bridgeData, err := os.ReadFile(filepath.Join(rendererDir, "api-bridge.js"))

	if err != nil {
		t.Fatalf("读不到 api-bridge.js: %v", err)
	}

	bridgeText := string(bridgeData)
	blockStart := strings.Index(bridgeText, "const METHODS = {")

	if blockStart < 0 {
		t.Fatal("api-bridge.js 里找不到 METHODS")
	}

	blockEnd := strings.Index(bridgeText[blockStart:], "};")

	if blockEnd < 0 {
		t.Fatal("METHODS 对象没有正常结束")
	}

	methodRe := regexp.MustCompile(`(?m)^\s{4}(\w+)\s*:\s*\d+`)
	declared := map[string]bool{}

	for _, match := range methodRe.FindAllStringSubmatch(
		bridgeText[blockStart:blockStart+blockEnd], -1,
	) {
		declared[match[1]] = true
	}

	// 事件订阅方法不在 METHODS 里，而是用 api.onXxx = (...) => on(...) 挂上去
	eventRe := regexp.MustCompile(`api\.(on\w+)\s*=`)

	for _, match := range eventRe.FindAllStringSubmatch(bridgeText, -1) {
		declared[match[1]] = true
	}

	if len(declared) == 0 {
		t.Fatal("没有解析到任何桥接方法，正则可能失效")
	}

	// 2. 页面实际调用的 api 方法
	callRe := regexp.MustCompile(`\b(?:this\.api|window\.stream32)\.(\w+)\s*(?:\(|\?\.\()`)
	used := map[string]bool{}

	for _, entry := range entries {
		name := entry.Name()

		if !strings.HasSuffix(name, ".js") ||
			strings.HasSuffix(name, ".bundle.js") ||
			name == "api-bridge.js" {
			continue
		}

		data, readErr := os.ReadFile(filepath.Join(rendererDir, name))

		if readErr != nil {
			continue
		}

		for _, match := range callRe.FindAllStringSubmatch(string(data), -1) {
			used[match[1]] = true
		}
	}

	// 浏览器/JS 内建对象上的调用不是我们的桥接方法，排除掉
	builtins := map[string]bool{
		"addEventListener": true, "removeEventListener": true,
		"then": true, "catch": true, "finally": true,
		"has":        true,
		"getWriter":  true,
		"getReader":  true,
	}

	missing := []string{}

	for name := range used {
		if builtins[name] {
			continue
		}

		if !declared[name] {
			missing = append(missing, name)
		}
	}

	if len(missing) > 0 {
		t.Fatalf("页面调用了桥接层没声明的方法（会 TypeError: not a function）: %v", missing)
	}

	t.Logf("核对通过：页面用到的 %d 个方法都已桥接", len(used))
}
