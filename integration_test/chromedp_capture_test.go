//go:build integration

package integration_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"fofaDetection/internal/fofa"
	"fofaDetection/internal/screenshot"
)

// TestCaptureUrlIntegration 这是一个真正稳定可运行的集成测试
func TestCaptureUrlIntegration(t *testing.T) {
	t.Log("Starting Chromedp Integration Test")

	// 1. 增大整体超时时间（集成测试必须这么写）
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	// 2. 启动浏览器（ExecAllocator）
	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx,
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("headless", true),
			chromedp.DisableGPU,
			chromedp.Flag("ignore-certificate-errors", true),
		)...,
	)
	defer allocCancel()

	// 3. 创建浏览器上下文
	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	defer browserCancel()

	// 4. 强制执行一次空任务确保 browser 启动成功
	if err := chromedp.Run(browserCtx); err != nil {
		t.Fatalf("Failed to start browser: %v", err)
	}

	// 你可以用一个简单且稳定的网站（不要用本地 localhost）
	testTarget := fofa.Result{
		Host: "https://www.lizuzhe.com",
		IP:   "93.184.216.34", // 可随便填
	}

	// 5. 调用真正的 CaptureUrl
	res := screenshot.CaptureUrl(browserCtx, testTarget)

	// 6. 检查结果
	if res.Error != nil {
		t.Fatalf("Capture failed: %v", res.Error)
	}

	if res.StatusCode != 200 {
		t.Errorf("Unexpected status code: %d", res.StatusCode)
	}

	if res.ImageFile == "" || !fileExists(res.ImageFile) {
		t.Errorf("Screenshot not saved: %s", res.ImageFile)
	}

	t.Logf("Title: %s", res.Title)
	t.Logf("Screenshot saved to: %s", res.ImageFile)
}

// 工具函数：检测文件是否存在
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
