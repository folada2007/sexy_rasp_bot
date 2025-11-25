package captchadisable

import (
	"context"
	"time"
	"github.com/chromedp/chromedp"
)

func NewBrowserContext() (context.Context, context.CancelFunc) {

	opts := append(
		chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
		chromedp.Flag("disable-gpu", false),
		chromedp.Flag("enable-automation", false),
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.UserAgent(
			"Mozilla/5.0 (Windows NT 10.0; Win64; x64) "+
				"AppleWebKit/537.36 (KHTML, like Gecko) "+
				"Chrome/123.0.0.0 Safari/537.36",
		),
		chromedp.Flag("use-fake-ui-for-media-stream", false),
		chromedp.Flag("disable-webgl", false),
		chromedp.Flag("disable-3d-apis", false),
		chromedp.Flag("enable-simple-cache-backend", true),
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
	)

	allocCtx, _ := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancel := chromedp.NewContext(allocCtx)

	chromedp.Run(ctx,
		chromedp.Sleep(2*time.Second),
	)

	return ctx, cancel
}
