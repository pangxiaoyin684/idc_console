package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("🚀 IDC Console - Mock 分支构建物与安全合规自动检验")
	fmt.Println("==================================================")

	hasError := false

	// 1. 检验前端内嵌静态资源完整性
	distPath := filepath.Join("apps", "server", "cmd", "server", "dist")
	indexHTML := filepath.Join(distPath, "index.html")
	assetsDir := filepath.Join(distPath, "assets")

	if _, err := os.Stat(indexHTML); os.IsNotExist(err) {
		fmt.Printf("❌ [FAIL] 缺失关键入口页面: %s\n", indexHTML)
		hasError = true
	} else {
		content, _ := os.ReadFile(indexHTML)
		htmlStr := string(content)
		if !strings.Contains(htmlStr, "胖小尹的作品集") {
			fmt.Printf("⚠️ [WARN] index.html 标题可能未包含作品集标识\n")
		} else {
			fmt.Println("✅ [PASS] 前端入口 index.html 完整且包含作品集标识")
		}
	}

	if entries, err := os.ReadDir(assetsDir); err != nil || len(entries) == 0 {
		fmt.Printf("❌ [FAIL] 缺失静态资源目录或文件为空: %s\n", assetsDir)
		hasError = true
	} else {
		fmt.Printf("✅ [PASS] 前端静态资源 assets 校验通过 (发现 %d 个 JS/CSS 模块文件)\n", len(entries))
	}

	// 2. 检验敏感生产凭据是否泄漏
	sensitiveFiles := []string{
		".env",
		".env.production",
		"id_rsa",
		"server.key",
	}

	for _, sf := range sensitiveFiles {
		if _, err := os.Stat(sf); err == nil {
			fmt.Printf("❌ [FAIL] 检测到未被忽略的敏感生产文件: %s，严禁提交到公开仓库！\n", sf)
			hasError = true
		}
	}

	// 3. 校验 Mock 字段与环境配置
	appMode := os.Getenv("APP_MODE")
	if appMode == "" {
		appMode = "mock" // 默认 mock
	}

	if appMode != "mock" {
		fmt.Printf("❌ [FAIL] 当前构建 APP_MODE=%s，mock 分支必须严格使用 APP_MODE=mock 构建！\n", appMode)
		hasError = true
	} else {
		fmt.Println("✅ [PASS] APP_MODE=mock 模拟数据环境配置正确注入")
	}

	// 4. 汇总结论
	fmt.Println("--------------------------------------------------")
	if hasError {
		fmt.Println("🚨 构建校验未通过！请修正上述错误后再重新触发自动化发布。")
		os.Exit(1)
	}

	fmt.Println("🎉 所有校验项全部合格！构建产物符合 Mock 分支发布标准。")
}
