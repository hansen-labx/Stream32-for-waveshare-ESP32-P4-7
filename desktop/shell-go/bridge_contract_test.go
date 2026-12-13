package main

import (
	"os"
	"regexp"
	"testing"
)

// 交叉核对：页面（api-bridge.js）声明的每个方法，dispatch 必须真的有实现。
//
// 这条测试挡住的是「后端尚未实现 xxx()」这类错误 —— 之前伴随屏的三个
// 接口就是声明了但后端只是个 `return nil, nil` 的空壳，页面调用看起来
// 成功、实际什么都没发生。
func TestEveryBridgeMethodIsImplemented(t *testing.T) {
	bridgePath := "../src/renderer/api-bridge.js"
	dispatchPath := "dispatch.go"

	bridgeData, err := os.ReadFile(bridgePath)

	if err != nil {
		t.Skipf("找不到 %s，跳过（安装形态）", bridgePath)
	}

	dispatchData, err := os.ReadFile(dispatchPath)

	if err != nil {
		t.Fatalf("读不到 dispatch.go: %v", err)
	}

	// 页面侧：METHODS 对象里的 key: 数字
	bridgeText := string(bridgeData)
	blockStart := indexOf(bridgeText, "const METHODS = {")
	blockEnd := indexOfFrom(bridgeText, "};", blockStart)

	if blockStart < 0 || blockEnd < 0 {
		t.Fatal("api-bridge.js 里找不到 METHODS 对象")
	}

	methodRe := regexp.MustCompile(`(?m)^\s{4}(\w+)\s*:\s*\d+`)
	declared := map[string]bool{}

	for _, match := range methodRe.FindAllStringSubmatch(bridgeText[blockStart:blockEnd], -1) {
		declared[match[1]] = true
	}

	if len(declared) == 0 {
		t.Fatal("没有解析到任何页面方法，正则可能失效了")
	}

	// 后端侧：case "xxx"
	caseRe := regexp.MustCompile(`case\s+"(\w+)"(?:,\s*"(\w+)")*`)
	handled := map[string]bool{}
	handledRe := regexp.MustCompile(`"(\w+)"`)

	for _, match := range caseRe.FindAllStringSubmatch(string(dispatchData), -1) {
		for _, name := range handledRe.FindAllStringSubmatch(match[0], -1) {
			handled[name[1]] = true
		}
	}

	// 空壳检测：`case "a", "b": return nil, nil` 这种不算实现
	stubRe := regexp.MustCompile(`case\s+((?:"\w+"(?:,\s*)?)+):\s*\n\s*return nil, nil`)

	for _, match := range stubRe.FindAllStringSubmatch(string(dispatchData), -1) {
		for _, name := range handledRe.FindAllStringSubmatch(match[1], -1) {
			delete(handled, name[1])
		}
	}

	missing := []string{}

	for name := range declared {
		if !handled[name] {
			missing = append(missing, name)
		}
	}

	if len(missing) > 0 {
		t.Fatalf("这些页面方法后端没有真正实现（会报“尚未实现”或静默无效）: %v", missing)
	}

	t.Logf("核对通过：%d 个页面方法都有后端实现", len(declared))
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}

	return -1
}

func indexOfFrom(haystack, needle string, from int) int {
	if from < 0 || from >= len(haystack) {
		return -1
	}

	offset := indexOf(haystack[from:], needle)

	if offset < 0 {
		return -1
	}

	return from + offset
}
