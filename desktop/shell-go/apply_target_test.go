package main

import (
	"os"
	"testing"
)

// applyTarget 是绕开前端同步状态机的独立路径，必须能正确把
// 「配置组的某一页」翻译成固件认识的 layout 消息。
func TestBuildLayoutLine(t *testing.T) {
	page := map[string]any{
		"rows": float64(2),
		"cols": float64(2),
		"keys": []any{
			map[string]any{
				"index": float64(0),
				"label": "复制",
				"color": "#172630",
			},
			map[string]any{
				"index": float64(3),
				"label": "翻页",
				"goPage": float64(1),
			},
			// 越界索引必须被丢掉，否则固件会读到不存在的槽位
			map[string]any{"index": float64(99), "label": "越界"},
		},
	}

	line, err := buildLayoutLine(page, 0, 2)

	if err != nil {
		t.Fatalf("buildLayoutLine: %v", err)
	}

	if line["type"] != "layout" {
		t.Fatalf("type 应为 layout，实际 %v", line["type"])
	}

	if line["rows"] != 2 || line["cols"] != 2 {
		t.Fatalf("行列数错误: %v x %v", line["rows"], line["cols"])
	}

	if line["of"] != 2 || line["page"] != 0 {
		t.Fatalf("页信息错误: page=%v of=%v", line["page"], line["of"])
	}

	keys, _ := line["keys"].([]any)

	if len(keys) != 2 {
		t.Fatalf("越界按键应被过滤，实际留下 %d 个", len(keys))
	}

	first, _ := keys[0].(map[string]any)

	if first["label"] != "复制" || first["color"] != "#172630" {
		t.Fatalf("第一个按键字段丢失: %v", first)
	}

	second, _ := keys[1].(map[string]any)

	if second["goPage"] != float64(1) {
		t.Fatalf("goPage 未透传: %v", second)
	}
}

// 无效页面要报错，不能发出半成品让板子显示空白。
func TestBuildLayoutLineRejectsBadGrid(t *testing.T) {
	cases := []map[string]any{
		{"rows": float64(0), "cols": float64(2)},
		{"rows": float64(2), "cols": float64(0)},
		{"cols": float64(2)},
	}

	for i, page := range cases {
		if _, err := buildLayoutLine(page, 0, 1); err == nil {
			t.Fatalf("case %d 应报错", i)
		}
	}
}

// applyTarget 在没有连接时必须明确报错，而不是静默成功。
func TestApplyTargetRequiresConnection(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "s32apply")
	defer os.RemoveAll(tmp)
	t.Setenv("APPDATA", tmp)

	store, err := NewStore()

	if err != nil {
		t.Fatal(err)
	}

	srv := &server{store: store}

	if _, err := srv.applyTarget("dev", "prof", 0); err == nil {
		t.Fatal("未连接时 applyTarget 必须报错")
	}
}
