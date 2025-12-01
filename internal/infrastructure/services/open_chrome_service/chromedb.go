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
			chromedp.Flag("headless", false),
			chromedp.Flag("hide-scrollbars", false),
			chromedp.Flag("mute-audio", false),
			chromedp.WindowSize(1200, 800))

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

func (c *SafeClient) OpenChromeSafe(link string) (string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var finalJSON string

	err := chromedp.Run(c.ctx,
		chromedp.Navigate(link),
		chromedp.WaitReady("body"),

		chromedp.ActionFunc(func(ctx context.Context) error {
			var pageContent string
			chromedp.Evaluate("document.body.innerHTML", &pageContent).Do(ctx)

			if isCaptcha(pageContent) {
				c.logger.Warn("captcha detected")
			}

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

func isCaptcha(content string) bool {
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
