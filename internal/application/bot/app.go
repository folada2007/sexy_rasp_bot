package bot

import (
	"context"
	"fmt"
	"time"

	"github.com/folada2007/sexy_rasp_bot/cmd/bot/router"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/config"
	"gopkg.in/telebot.v4"
)

type Options func(*BotApp) error

type BotApp struct {
	bot                  *telebot.Bot
	cfg                  *config.BotConfiguration
	logger               repo.Logger
	sheduleAPIRepository repo.Shedule
	router               *router.Router
}

func NewBotApi(options ...Options) (*BotApp, error) {
	var app BotApp

	for _, option := range options {
		if err := option(&app); err != nil {
			return nil, fmt.Errorf("error build bot api %s", err.Error())
		}
	}

	bot, err := telebot.NewBot(telebot.Settings{
		Token:  app.cfg.Telegram.TelegramToken,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	})

	if err != nil {
		return nil, fmt.Errorf("error creating new bot: %s", err)
	}

	app2 := BotApp{
		bot:                  bot,
		cfg:                  app.cfg,
		logger:               app.logger,
		sheduleAPIRepository: app.sheduleAPIRepository,
		router:               app.router,
	}

	app2.setupRoutes()
	return &app2, nil
}

func (b *BotApp) Run(ctx context.Context) error {
	b.logger.Info("Starting Telegram bot...")

	go b.bot.Start()

	<-ctx.Done()
	b.logger.Info("Stopping Telegram bot...")
	b.bot.Stop()

	return nil
}

func WithLogger(logger repo.Logger) Options {
	return func(app *BotApp) error {
		if logger == nil {
			return fmt.Errorf("cannot use empty logger")
		}
		app.logger = logger
		return nil
	}
}

func WithConfiguration(cfg *config.BotConfiguration) Options {
	return func(app *BotApp) error {
		if cfg == nil {
			return fmt.Errorf("cannot use empty configuration")
		}
		app.cfg = cfg
		return nil
	}
}

func WithSheduleAPIRepository(sheduleAPIRepository repo.Shedule) Options {
	return func(app *BotApp) error {
		app.sheduleAPIRepository = sheduleAPIRepository
		return nil
	}
}

func WithRouter(router *router.Router) Options {
	return func(app *BotApp) error {
		if router == nil {
			return fmt.Errorf("error router cannot be empty")
		}
		app.router = router
		return nil
	}
}

func (b *BotApp) setupRoutes() {}
