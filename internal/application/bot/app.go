package bot

import (
	"context"
	"fmt"
	"time"

	"github.com/folada2007/sexy_rasp_bot/internal/bot/handler"
	"github.com/folada2007/sexy_rasp_bot/internal/bot/handler/middleware"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/model"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/schedule"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/config"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/services"
	"gopkg.in/telebot.v4"
)

type Options func(*BotApp) error

type BotApp struct {
	bot                  *telebot.Bot
	cfg                  *config.BotConfiguration
	logger               logger.Logger
	sheduleAPIRepository schedule.Schedule
	botService           *services.BotService
	userService          *services.UserService
	FSMMiddleware        *middleware.FSMMiddleware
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
		botService:           app.botService,
		userService:          app.userService,
		FSMMiddleware:        app.FSMMiddleware,
	}

	app2.setupRoutes()
	return &app2, nil
}

func (b *BotApp) Run(ctx context.Context) error {
	b.logger.Info("Starting Telegram bot...")
	b.setupRoutes()

	go b.bot.Start()

	<-ctx.Done()
	b.logger.Info("Stopping Telegram bot...")
	b.bot.Stop()

	return nil
}

func WithLogger(logger logger.Logger) Options {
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

func WithSheduleAPIRepository(sheduleAPIRepository schedule.Schedule) Options {
	return func(app *BotApp) error {
		app.sheduleAPIRepository = sheduleAPIRepository
		return nil
	}
}

func WithBotServices(bs *services.BotService) Options {
	return func(app *BotApp) error {
		if bs == nil {
			return fmt.Errorf("bot services cannot be nil")
		}
		app.botService = bs
		return nil
	}
}

func WithUserService(us *services.UserService) Options {
	return func(app *BotApp) error {
		if us == nil {
			return fmt.Errorf("user service cannot be nil")
		}
		app.userService = us
		return nil
	}
}

func WithFSMMiddleware(m *middleware.FSMMiddleware) Options {
	return func(app *BotApp) error {
		if m == nil {
			return fmt.Errorf("FSMMiddleware cannot be nil")
		}

		app.FSMMiddleware = m
		return nil
	}
}

func (b *BotApp) setupRoutes() {

	searchKeybord := telebot.ReplyMarkup{}
	calendarNavButton := telebot.InlineButton{Unique: "calendar_nav"}
	calendarSelectButton := telebot.InlineButton{Unique: "calendar_select"}

	h := handler.NewHandler(b.logger, b.botService, b.bot, *b.userService, &searchKeybord, b.cfg.Telegram.TelegramAdmin)
	b.bot.Use(b.FSMMiddleware.Middleware)

	groupSearchButton := searchKeybord.Data("по группе", "input_group")
	teatcherSearchButton := searchKeybord.Data("по учителю", "input_teacher")
	roomSearchButton := searchKeybord.Data("по кабинету", "input_room")
	searchKeybord.Inline(
		searchKeybord.Row(groupSearchButton),
		searchKeybord.Row(teatcherSearchButton),
		searchKeybord.Row(roomSearchButton),
	)

	b.bot.Handle(&groupSearchButton, func(c telebot.Context) error {
		user_id := c.Sender().ID

		b.userService.SetStateAndType(int(user_id), groupSearchButton.Unique, groupSearchButton.Unique)

		_ = c.Respond()
		deleteSearchMessage(c, b.bot)

		return c.Send("Укажите название группы")
	})
	b.bot.Handle(&teatcherSearchButton, func(c telebot.Context) error {
		user_id := c.Sender().ID

		b.userService.SetStateAndType(int(user_id), teatcherSearchButton.Unique, teatcherSearchButton.Unique)

		_ = c.Respond()
		deleteSearchMessage(c, b.bot)

		return c.Send("Укажите имя преподавателя которого ищите в формате ФИО")
	})
	b.bot.Handle(&roomSearchButton, func(c telebot.Context) error {
		user_id := c.Sender().ID

		b.userService.SetStateAndType(int(user_id), roomSearchButton.Unique, roomSearchButton.Unique)

		_ = c.Respond()
		deleteSearchMessage(c, b.bot)

		return c.Send("Укажите номер ебучего кабинета в формате *5/512")
	})

	b.bot.Handle("/start", h.StartHandler)
	b.bot.Handle("/registration", h.RegisterNewUser)
	b.FSMMiddleware.Register(groupSearchButton.Unique, h.GetScheduleHandler)
	b.FSMMiddleware.Register(teatcherSearchButton.Unique, h.GetScheduleHandler)
	b.FSMMiddleware.Register(roomSearchButton.Unique, h.GetScheduleHandler)
	b.FSMMiddleware.Register(string(model.StateSelectDate), h.HandleDateSelection)
	b.bot.Handle(&calendarNavButton, h.HandleDateSelection)
	b.bot.Handle(&calendarSelectButton, h.HandleDateSelection)
	b.bot.Handle(telebot.OnText, h.DefaultHandler)
}

func deleteSearchMessage(c telebot.Context, bot *telebot.Bot) {
	if cb := c.Callback(); cb != nil && cb.Message != nil {
		_ = bot.Delete(cb.Message)
		return
	}

	if msg := c.Message(); msg != nil {
		_ = bot.Delete(msg)
	}
}
