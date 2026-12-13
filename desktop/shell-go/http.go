package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// httpGet 是一个带超时的极简 GET，只用来查 GitHub 的发布信息。
//
// 不引入第三方 HTTP 库：需求就是「取一段 JSON」，标准库够用，
// 也省掉依赖管理和审计成本。
func httpGet(url string, timeout time.Duration) ([]byte, error) {
	client := &http.Client{Timeout: timeout}

	request, err := http.NewRequest(http.MethodGet, url, nil)

	if err != nil {
		return nil, err
	}

	// GitHub 的 API 要求带 User-Agent
	request.Header.Set("User-Agent", appName+"/"+appVersion)
	request.Header.Set("Accept", "application/vnd.github+json")

	response, err := client.Do(request)

	if err != nil {
		return nil, err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub 返回 %d", response.StatusCode)
	}

	// 限制读取上限，避免异常响应把内存吃满
	return io.ReadAll(io.LimitReader(response.Body, 4<<20))
}
