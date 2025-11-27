package screenshot

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	"fofaDetection/internal/fofa"

	"fofaDetection/internal/config"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

type ScreenshotResult struct {
	URL        string
	StatusCode int
	Title      string
	ImageFile  string
	Error      error
}

var invalidFilenameChars = regexp.MustCompile(`[<>:"/\\|?*]`)

func captureWorker(browserCtx context.Context, inputChan <-chan fofa.Result, outputChan chan<- ScreenshotResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for target := range inputChan {
		tabCtx, cancel := chromedp.NewContext(browserCtx)
		result := CaptureUrl(tabCtx, target)
		cancel()
		outputChan <- result
	}
}

// CaptureUrl 执行截图操作（使用 chromedp）
func CaptureUrl(ctx context.Context, target fofa.Result) ScreenshotResult {
	// 默认结果，以防失败
	res := ScreenshotResult{
		URL:        target.Host,
		StatusCode: 0,
		Title:      "N/A",
		ImageFile:  "",
	}

	// 设置请求超时
	taskCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var buf []byte
	var title string
	var finalURL string
	var statusCode int32 = 0

	chromedp.ListenTarget(taskCtx, func(ev interface{}) {
		if ev, ok := ev.(*network.EventResponseReceived); ok {
			if ev.Response.URL == target.Host || strings.HasPrefix(ev.Response.URL, target.Host) {
				statusCode = int32(ev.Response.Status)
			}
		}
	})

	// 确保 Host 包含协议
	urlToNavigate := target.Host
	if !strings.HasPrefix(urlToNavigate, "http") {
		urlToNavigate = "http://" + urlToNavigate
	}

	err := chromedp.Run(taskCtx,
		// 导航到目标 URL，并等待网络空闲
		chromedp.Tasks{
			chromedp.Navigate(urlToNavigate),
			chromedp.WaitReady("body"),
			chromedp.Sleep(3 * time.Second),
			chromedp.ActionFunc(func(ctx context.Context) error {
				// 获取最终 URL 和标题
				finalURL = target.Host // 在监听器中获取状态码

				// 获取最终标题
				return chromedp.Title(&title).Do(ctx)
			}),
			// 截取整个页面的完整高度
			chromedp.FullScreenshot(&buf, 90),
		},
	)

	if err != nil {
		res.Error = fmt.Errorf("chromedp task failed: %w", err)
		res.StatusCode = int(statusCode)
		return res
	}
	safeIP := strings.ReplaceAll(target.IP, ":", "_")
	safeIP = invalidFilenameChars.ReplaceAllString(safeIP, "")
	safeIP = strings.TrimSpace(safeIP)
	filename := fmt.Sprintf("screenshots/%s.png", safeIP)
	if target.IP == "" {
		filename = fmt.Sprintf("screenshots/unknown_%s.png", time.Now().Format("20060102150405"))
	}

	if err := ioutil.WriteFile(filename, buf, 0644); err != nil {
		// 确保错误信息包含文件名
		res.Error = fmt.Errorf("failed to save screenshot: open %s: %w", filename, err)
		return res
	}
	return ScreenshotResult{
		URL:        finalURL,
		StatusCode: int(statusCode),
		Title:      title,
		ImageFile:  filename,
		Error:      nil,
	}
}

func RunCaptures(results []fofa.Result, concurrency int) []ScreenshotResult {
	log.Println("Starting headless browser...")

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		// 核心配置
		chromedp.Flag("ignore-certificate-errors", true),
		chromedp.DisableGPU, // 推荐：提高稳定性，减少资源占用

		// 确保无头模式打开（通常默认已包含，但明确指定更安全）
		chromedp.Flag("headless", true),
	)

	if config.Cfg.Proxy != "" {
		// 检查代理格式是否正确（例如，是否以 http:// 或 socks5:// 开头）
		if !strings.HasPrefix(config.Cfg.Proxy, "http") && !strings.HasPrefix(config.Cfg.Proxy, "socks") {
			log.Printf("Warning: Proxy string '%s' may be missing protocol prefix (http:// or socks5://).", config.Cfg.Proxy)
			// 这里可以添加更严格的检查或直接报错
		}
		opts = append(opts, chromedp.ProxyServer(config.Cfg.Proxy))
	}

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	browserCtx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	if err := chromedp.Run(browserCtx); err != nil {
		log.Fatalf("Failed to start browser: %v", err)
	}
	log.Println("Headless browser started successfully.")

	var wg sync.WaitGroup
	inputChan := make(chan fofa.Result, concurrency)
	outputChan := make(chan ScreenshotResult, len(results))

	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go captureWorker(browserCtx, inputChan, outputChan, &wg)
	}
	for _, result := range results {
		inputChan <- result
	}

	close(inputChan)
	wg.Wait()
	close(outputChan)

	// 收集所有结果
	screenshotResults := make([]ScreenshotResult, 0, len(results))
	for res := range outputChan {
		screenshotResults = append(screenshotResults, res)
	}

	return screenshotResults
}
