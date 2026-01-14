package chrome

import (
	"bufio"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/anti-captcha/anticaptcha-go"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
)

type SafeClient struct {
	parentCtx context.Context
	cancel    context.CancelFunc
	logger    logger.Logger
	semaphore chan struct{}

	muProxy     sync.RWMutex
	activeProxy string
	manualMode  bool
	apiKey      string
	muCaptcha    sync.Mutex
    condCaptcha  *sync.Cond
    isSolving    bool
}

const (
	maxConcurrentTabs = 5
	middlemanAddr     = "127.0.0.1:8888"
)

var (
	instance *SafeClient
	once     sync.Once
)

func (c *SafeClient) SetManualMode(val bool) {
	c.muProxy.Lock()
	defer c.muProxy.Unlock()
	c.manualMode = val

	status := "выкл"
	if val {
		status = "вкл"
	}
	c.logger.Info("Ручной режим прокси: "+status, nil)
}

func GetSafeClient(l logger.Logger, apiKey string, chromeURL string) *SafeClient {
	once.Do(func() {
		l.Info("Инициализация браузерной системы...", nil)

		opts := []chromedp.RemoteAllocatorOption{}
		allocCtx, allocCancel := chromedp.NewRemoteAllocator(context.Background(), chromeURL, opts...)

		instance = &SafeClient{
			parentCtx:   allocCtx,
			logger:      l,
			cancel:      allocCancel,
			semaphore:   make(chan struct{}, maxConcurrentTabs),
			activeProxy: "127.0.0.1:9090",
			apiKey:      apiKey,
		}
		instance.condCaptcha = sync.NewCond(&instance.muCaptcha)

		go instance.startMiddleman()
	})
	return instance
}

func (c *SafeClient) startMiddleman() {
	server := &http.Server{
		Addr: middlemanAddr,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c.muProxy.RLock()
			rawTarget := c.activeProxy
			c.muProxy.RUnlock()

			auth := ""
			addr := rawTarget
			if strings.Contains(rawTarget, "@") {
				parts := strings.Split(rawTarget, "@")
				auth = parts[0]
				addr = parts[1]
			}

			if r.Method == http.MethodConnect {
				destConn, err := net.DialTimeout("tcp", addr, 10*time.Second)
				if err != nil {
					http.Error(w, err.Error(), http.StatusServiceUnavailable)
					return
				}

				connectReq := fmt.Sprintf("CONNECT %s HTTP/1.1\r\n", r.Host)
				if auth != "" {
					basicAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte(auth))
					connectReq += fmt.Sprintf("Proxy-Authorization: %s\r\n", basicAuth)
				}
				connectReq += "\r\n"

				destConn.Write([]byte(connectReq))

				br := bufio.NewReader(destConn)
				res, err := http.ReadResponse(br, nil)
				if err != nil || res.StatusCode != 200 {
					destConn.Close()
					http.Error(w, "Proxy handshaking failed", http.StatusBadGateway)
					return
				}

				w.WriteHeader(http.StatusOK)
				hijacker, ok := w.(http.Hijacker)
				if !ok {
					destConn.Close()
					return
				}
				clientConn, _, _ := hijacker.Hijack()

				go func() { defer destConn.Close(); defer clientConn.Close(); io.Copy(destConn, clientConn) }()
				go func() { defer destConn.Close(); defer clientConn.Close(); io.Copy(clientConn, destConn) }()
				return
			}

			transport := &http.Transport{
				Proxy: func(req *http.Request) (*url.URL, error) {
					return url.Parse("http://" + rawTarget)
				},
			}
			resp, err := transport.RoundTrip(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusServiceUnavailable)
				return
			}
			defer resp.Body.Close()
			for k, vv := range resp.Header {
				for _, v := range vv {
					w.Header().Add(k, v)
				}
			}
			w.WriteHeader(resp.StatusCode)
			io.Copy(w, resp.Body)
		}),
	}
	c.logger.Info("Middleman запущен на "+middlemanAddr, nil)
	server.ListenAndServe()
}

func (c *SafeClient) HumanMove(ctx context.Context, x, y int) error {
	steps := 3 + rand.Intn(4)
	for i := 0; i < steps; i++ {
		curX := float64(x + rand.Intn(10) - 5)
		curY := float64(y + rand.Intn(10) - 5)
		if err := chromedp.MouseEvent("mouseMoved", curX, curY).Do(ctx); err != nil {
			return err
		}

		time.Sleep(time.Duration(5+rand.Intn(10)) * time.Millisecond)
	}
	return nil
}

func (c *SafeClient) PassYandexFull(ctx context.Context, apiKey string) error {
	c.logger.Info("Запуск пробива капчи...", nil)

	_ = chromedp.Run(ctx, chromedp.Evaluate(`window.scrollTo(0, 0);`, nil))
    time.Sleep(1 * time.Second)

    iframeSelector := "iframe[data-testid='checkbox-iframe']"
    var nodes []*cdp.Node
    if err := chromedp.Run(ctx, chromedp.Nodes(iframeSelector, &nodes, chromedp.AtLeast(0))); err != nil {
        return err
    }

    // 2. Получаем геометрию
    var model *dom.BoxModel
    _ = chromedp.Run(ctx, chromedp.ActionFunc(func(ctx context.Context) error {
        var err error
        model, err = dom.GetBoxModel().WithNodeID(nodes[0].NodeID).Do(ctx)
        return err
    }))

    // 3. Уточняем координаты с учетом возможного смещения вьюпорта
    // Content[0] - X, Content[1] - Y. 
    // Если Chrome в режиме --app, то fX и fY должны быть чистыми.
    fX := model.Content[0]
    fY := model.Content[1]

    c.logger.Info(fmt.Sprintf("ТОЧНЫЕ КООРДИНАТЫ: X=%.1f Y=%.1f", fX, fY), nil)

	fW, fH := float64(model.Width), float64(model.Height)

	c.logger.Info("Шаг 1: Тяну слайдер...", nil)
	sliderStartX := fX + (fW * 0.15)
	sliderCenterY := fY + (fH / 2)

	err := chromedp.Run(ctx,
		chromedp.MouseEvent(input.MousePressed, sliderStartX, sliderCenterY, chromedp.Button(string(input.Left))),
		chromedp.ActionFunc(func(ctx context.Context) error {
			steps := 30
			for i := 1; i <= steps; i++ {
				curX := sliderStartX + (fW * 0.75 * float64(i) / float64(steps))
				_ = input.DispatchMouseEvent(input.MouseMoved, curX, sliderCenterY).WithButton(input.Left).Do(ctx)
				time.Sleep(time.Duration(15+rand.Intn(10)) * time.Millisecond)
			}
			return nil
		}),
		chromedp.MouseEvent(input.MouseReleased, fX+(fW*0.9), sliderCenterY, chromedp.Button(string(input.Left))),
	)
	if err != nil {
		return fmt.Errorf("ошибка при протяжке слайдера: %w", err)
	}

	for attempt := 1; attempt <= 5; attempt++ {
		c.logger.Info(fmt.Sprintf("Ожидание результата (попытка %d)...", attempt), nil)
		time.Sleep(5 * time.Second)

		var challengeVisible bool
		_ = chromedp.Run(ctx, chromedp.Evaluate(`
			(function() {
				const overlay = document.querySelector('.SmartCaptcha-Overlay');
				if (overlay && overlay.offsetHeight > 0) return true;
				return document.querySelectorAll('iframe[src*="captcha"]').length > 0;
			})()
		`, &challengeVisible))

		if !challengeVisible {
			c.logger.Info("Капча больше не обнаружена. Вероятно, пройдена", nil)
			return nil
		}

		var buf []byte
		if err := chromedp.Run(ctx, chromedp.Screenshot(iframeSelector, &buf, chromedp.ByQuery)); err != nil {
			c.logger.Warn("Не удалось сделать скриншот, проверяю снова...", nil)
			continue
		}

		ac := anticaptcha.NewClient(apiKey)
		rawPoints, err := ac.SolveImageToCoordinates(base64.StdEncoding.EncodeToString(buf), anticaptcha.ImageToCoordinates{
			Comment: "Click icons in order",
			Mode:    "points",
		})

		if err != nil {
			c.logger.Info("Символы не найдены на картинке. Жду...", nil)
			continue
		}

		c.logger.Info(fmt.Sprintf("Решаю символы (точек: %d)...", len(rawPoints)), nil)

		for _, p := range rawPoints {
			point, _ := p.(map[string]interface{})
			tx, ty := fX+c.convertToFloat(point["x"]), fY+c.convertToFloat(point["y"])
			_ = c.HumanMove(ctx, int(tx), int(ty))
			_ = chromedp.Run(ctx,
				chromedp.MouseEvent(input.MousePressed, tx, ty, chromedp.Button(string(input.Left))),
				chromedp.Sleep(time.Duration(100)*time.Millisecond),
				chromedp.MouseEvent(input.MouseReleased, tx, ty, chromedp.Button(string(input.Left))),
			)
			time.Sleep(500 * time.Millisecond)
		}

		c.logger.Info("Нажимаю кнопку 'Отправить'...", nil)
		submitX, submitY := fX+fW-60, fY+fH-25
		_ = chromedp.Run(ctx,
			chromedp.MouseEvent(input.MousePressed, submitX, submitY, chromedp.Button(string(input.Left))),
			chromedp.MouseEvent(input.MouseReleased, submitX, submitY, chromedp.Button(string(input.Left))),
		)
	}

	return fmt.Errorf("превышено количество попыток прохождения")
}

func (c *SafeClient) convertToFloat(v interface{}) float64 {
	switch i := v.(type) {
	case float64:
		return i
	case float32:
		return float64(i)
	case int:
		return float64(i)
	case int64:
		return float64(i)
	default:
		return 0
	}
}

func (c *SafeClient) SolveSlider(ctx context.Context) error {
	handleSelector := ".Thumb"
	trackSelector := ".Track"

	if err := chromedp.Run(ctx, chromedp.WaitVisible(handleSelector, chromedp.ByQuery)); err != nil {
		return fmt.Errorf("ползунок .Thumb не найден: %w", err)
	}

	var x, y, width float64
	err := chromedp.Run(ctx, chromedp.Evaluate(fmt.Sprintf(`
		(function() {
			const thumb = document.querySelector('%s');
			const track = document.querySelector('%s');
			const tRect = thumb.getBoundingClientRect();
			const trRect = track.getBoundingClientRect();
			return [
				tRect.left + tRect.width / 2,
				tRect.top + tRect.height / 2,
				trRect.width - tRect.width
			];
		})()
	`, handleSelector, trackSelector), []interface{}{&x, &y, &width}))

	if err != nil {
		return fmt.Errorf("ошибка получения координат: %w", err)
	}

	return chromedp.Run(ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		if err := input.DispatchMouseEvent(input.MousePressed, x, y).
			WithButton(input.Left).WithClickCount(1).Do(ctx); err != nil {
			return err
		}

		steps := 20 + rand.Intn(10)
		for i := 0; i <= steps; i++ {
			fraction := float64(i) / float64(steps)
			curX := x + (width * fraction)
			curY := y + float64(rand.Intn(3)-1)

			if err := input.DispatchMouseEvent(input.MouseMoved, curX, curY).
				WithButton(input.Left).Do(ctx); err != nil {
				return err
			}
			time.Sleep(time.Duration(10+rand.Intn(20)) * time.Millisecond)
		}
		return input.DispatchMouseEvent(input.MouseReleased, x+width, y).
			WithButton(input.Left).Do(ctx)
	}))
}

func (c *SafeClient) Close() {
	if c.cancel != nil {
		c.cancel()
	}
}

func (c *SafeClient) Watchdog(notifier *TelegramNotifier) {
	ticker := time.NewTicker(3 * time.Minute)
	for range ticker.C {

		c.muProxy.RLock()
		isManual := c.manualMode
		c.muProxy.RUnlock()

		if isManual {
			continue
		}

		newProxy := c.GetBestProxy()
		if newProxy == "" {
			notifier.Send("ВСЕ КАНАЛЫ РФ МЕРТВЫ!")
			continue
		}

		cleanAddr := strings.Replace(newProxy, "http://", "", 1)

		c.muProxy.Lock()
		if c.activeProxy != cleanAddr {
			c.activeProxy = cleanAddr
			notifier.Send(fmt.Sprintf("Переключено на: %s", cleanAddr))
		}
		c.muProxy.Unlock()
	}
}

func (c *SafeClient) GetStatusReport() string {
	c.muProxy.RLock()
	defer c.muProxy.RUnlock()

	mode := "Автоматический"
	if c.manualMode {
		mode = "Ручной"
	}

	return fmt.Sprintf("Статус системы:\nРежим: %s\nАктивный прокси: %s", mode, c.activeProxy)
}

func (c *SafeClient) OpenChromeSafe(link string) string {
	c.muCaptcha.Lock()
	for c.isSolving {
		c.logger.Info("Очередь: жду завершения решения капчи другим запросом...", nil)
		c.condCaptcha.Wait() 
	}
	c.muCaptcha.Unlock()

	c.semaphore <- struct{}{}
	defer func() { <-c.semaphore }()

	var finalJSON string

	ctx, cancel := chromedp.NewContext(c.parentCtx)
	defer cancel()

	ctx, timeoutCancel := context.WithTimeout(ctx, 120*time.Second)
	defer timeoutCancel()

	runQuery := func() error {
		return chromedp.Run(ctx,
			chromedp.Navigate(link),
			chromedp.WaitReady("body"),
			chromedp.Sleep(1*time.Second),
			chromedp.Evaluate("document.documentElement.innerText", &finalJSON),
		)
	}

	if err := runQuery(); err != nil {
		c.logger.Error("Ошибка загрузки", logger.Field{"err": err.Error()})
		return ""
	}

	if c.IsCaptcha(finalJSON) {
		c.muCaptcha.Lock()
		if !c.isSolving {
			c.isSolving = true
			c.muCaptcha.Unlock()

			c.logger.Info("ОБНАРУЖЕНА КАПЧА! Блокирую очередь и начинаю обход...", nil)
			
			err := c.PassYandexFull(ctx, c.apiKey)
			
			c.muCaptcha.Lock()
			c.isSolving = false
			c.condCaptcha.Broadcast()
			c.muCaptcha.Unlock()

			if err != nil {
				c.logger.Error("Не удалось пробить капчу", logger.Field{"err": err.Error()})
				return ""
			}

			_ = chromedp.Run(ctx, chromedp.Evaluate("document.documentElement.innerText", &finalJSON))
			
		} else {
			c.muCaptcha.Unlock()
			return c.OpenChromeSafe(link)
		}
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

func (c *SafeClient) ForceSwitchProxy(targetName string) string {
	c.muProxy.Lock()
	defer c.muProxy.Unlock()

	var newAddr string
	switch targetName {
	case "phone":
		newAddr = "127.0.0.1:9090"
	case "server":
		newAddr = "ufJL95Um:9xhWmHQB@91.221.39.96:62520"
	default:
		return "Неизвестный тип прокси"
	}

	c.activeProxy = strings.Replace(newAddr, "http://", "", 1)
	return fmt.Sprintf("Прокси успешно изменен на: %s", targetName)
}
