package screenshot

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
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

func captureWorker(browserCtx context.Context, inputChan <-chan fofa.Result, outputChan chan<- ScreenshotResult, wg *sync.WaitGroup) {
	defer wg.Done()
	tabCtx, cancel := chromedp.NewContext(browserCtx)
	defer cancel()
	for target := range inputChan {
		result := CaptureUrl(tabCtx, target)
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
		res.StatusCode = int(statusCode) // 尝试返回捕获到的状态码
		return res
	}

	filename := fmt.Sprintf("screenshots/%s_%s.png", target.IP, target.Port)
	if err := ioutil.WriteFile(filename, buf, 0644); err != nil {
		res.Error = fmt.Errorf("failed to save screenshot: %w", err)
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
		chromedp.Flag("ignore-certificate-errors", true), // 忽略证书错误
	)
	if config.Cfg.Proxy != "" {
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
