package main

import (
	"path/filepath"
)

// filepathGlobImpl 单独放一个文件，避免在平台文件里引 path/filepath
// 时各平台构建标签互相牵连。
func filepathGlobImpl(pattern string) ([]string, error) {
	return filepath.Glob(pattern)
}
