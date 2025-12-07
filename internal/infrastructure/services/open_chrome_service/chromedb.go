package chrome

import (
	"context"
	"log"
	"sync"

	"github.com/chromedp/chromedp"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
)

type SafeClient struct {
	ctx    context.Context
	cancel context.CancelFunc
	mu     sync.Mutex
	logger logger.Logger
}

var (
	instance *SafeClient
	once     sync.Once
)

func GetSafeClient(logger logger.Logger) *SafeClient {
	once.Do(func() {
		log.Println("start browser")

		opts := append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("headless", true),
			chromedp.Flag("disable-gpu", true),
			chromedp.Flag("no-sandbox", true),
			chromedp.Flag("disable-dev-shm-usage", true), 
			chromedp.Flag("remote-debugging-port", "9222"),
			chromedp.Flag("disable-extensions", true),
			chromedp.Flag("disable-default-apps", true),
			chromedp.Flag("no-first-run", true),
			chromedp.Flag("no-default-browser-check", true),
			chromedp.UserAgent("Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
			chromedp.WindowSize(1920, 1080),
		)

		allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
		ctx, cancel := chromedp.NewContext(allocCtx)

		instance = &SafeClient{
			ctx: ctx,
			cancel: func() {
				cancel()
				allocCancel()
			},
			logger: logger,
		}
	})
	return instance
}

func (c *SafeClient) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cancel != nil {
		c.cancel()
		c.logger.Info("Браузер закрыт")
	}
}

func (c *SafeClient) OpenChromeSafe(link string) string {
	c.mu.Lock()
	defer c.mu.Unlock()

	var finalJSON string

	err := chromedp.Run(c.ctx,
		chromedp.Navigate(link),
		chromedp.WaitReady("body"),

		chromedp.ActionFunc(func(ctx context.Context) error {
			var pageContent string
			chromedp.Evaluate("document.body.innerHTML", &pageContent).Do(ctx)

			return nil
		}),

		chromedp.Evaluate("document.body.textContent", &finalJSON),
	)

	if err != nil {
		c.logger.Error("error open browser:", logger.Field{
			"err": err,
		})
	}

	return finalJSON
}

func (c *SafeClient) IsCaptcha(content string) bool {
	return contains(content, "captcha") ||
		contains(content, "recaptcha") ||
		contains(content, "Подтвердите") ||
		contains(content, "робот")
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
