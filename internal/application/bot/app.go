package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/folada2007/sexy_rasp_bot/internal/bot/handler"
	"github.com/folada2007/sexy_rasp_bot/internal/bot/handler/middleware"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/model"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/schedule"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/config"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/services"
	chrome "github.com/folada2007/sexy_rasp_bot/internal/infrastructure/services/open_chrome_service"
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
	client *chrome.SafeClient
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
		client: app.client,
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

func WithSafeClient(client *chrome.SafeClient) Options {
	return func(app *BotApp) error {
		if client == nil {
			return fmt.Errorf("chrome safe client cannot be nil")
		}
		app.client = client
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
	forcedCall := telebot.ReplyMarkup{}
	proxyKeyboard := telebot.ReplyMarkup{}

	calendarNavButton := telebot.InlineButton{Unique: "calendar_nav"}
	calendarSelectButton := telebot.InlineButton{Unique: "calendar_select"}

	h := handler.NewHandler(b.logger, b.botService, b.bot, *b.userService, &searchKeybord, &forcedCall, b.cfg.Telegram.TelegramAdmin)
	b.bot.Use(b.FSMMiddleware.Middleware)

	groupSearchButton := searchKeybord.Data("по группе", "input_group")
	teatcherSearchButton := searchKeybord.Data("по учителю", "input_teacher")
	roomSearchButton := searchKeybord.Data("по кабинету", "input_room")
	forcedCalendarCall := forcedCall.Data("вернуться к выбору даты™", "force_call_calendar")
	forcedNextDay := forcedCall.Data(">", "force_day", "next")
	forcedAfterDay := forcedCall.Data("<", "force_day", "prev")
	btnProxyServer := proxyKeyboard.Data("Прокси сервера", "set_proxy_server")
	btnProxyPhone := proxyKeyboard.Data("Прокси телефона админа", "set_proxy_phone")
	btnProxyAuto := proxyKeyboard.Data("Авто-режим", "set_proxy_auto")
	btnProxyStatus := proxyKeyboard.Data("Статус прокси", "get_proxy_status")

	proxyKeyboard.Inline(
		proxyKeyboard.Row(btnProxyServer, btnProxyPhone),
		proxyKeyboard.Row(btnProxyAuto, btnProxyStatus),
	)

	forcedCall.Inline(
		forcedCall.Row(forcedAfterDay, forcedCalendarCall, forcedNextDay),
	)

	searchKeybord.Inline(
		searchKeybord.Row(groupSearchButton),
		searchKeybord.Row(teatcherSearchButton),
		searchKeybord.Row(roomSearchButton),
	)

	b.bot.Handle(&btnProxyServer, func(c telebot.Context) error {
		_ = c.Respond()
		b.client.SetManualMode(true) 
		res := b.client.ForceSwitchProxy("server")
		return c.Edit(res+"\n\n авто-управление выключено ебись теперь сам с этими прокси", &proxyKeyboard, telebot.ModeHTML)
	})

	
	b.bot.Handle(&btnProxyServer, func(c telebot.Context) error {
    _ = c.Respond()
    b.client.SetManualMode(true) 
    res := b.client.ForceSwitchProxy("server")
    
    msg := fmt.Sprintf(
        "<blockquote>"+
        "──────────✧──────────\n"+
        "✧ <b>Режим: proxy сервер</b>\n"+
        "- %s\n"+
        "- Статус: Ручное управление\n"+
        "- <i>Ебись теперь сам с этими прокси</i>\n"+
        "──────────✧──────────\n"+
        "</blockquote>",
        res,
    )
    return c.Edit(msg, &proxyKeyboard, telebot.ModeHTML)
})

b.bot.Handle(&btnProxyPhone, func(c telebot.Context) error {
    _ = c.Respond()
    b.client.SetManualMode(true) 
    res := b.client.ForceSwitchProxy("phone")
    
    msg := fmt.Sprintf(
        "<blockquote>"+
        "──────────✧──────────\n"+
        "✧ <b>Режим: мобильный прокси </b>\n"+
        "- %s\n"+
        "- Статус: Ручное управление\n"+
        "- <i>денег на постоянный мобильный прокси нет,\n так что, если этот отъебнет, то дальше с серверным прокси ебитесь ок?</i>\n"+
        "──────────✧──────────\n"+
        "</blockquote>",
        res,
    )
    return c.Edit(msg, &proxyKeyboard, telebot.ModeHTML)
})

b.bot.Handle(&btnProxyAuto, func(c telebot.Context) error {
    _ = c.Respond()
    b.client.SetManualMode(false) 
    
    msg := "<blockquote>" +
           "──────────✧──────────\n" +
           "✧ <b>Авто-управление</b>\n" +
           "- Система: Watchdog запущена\n" +
           "- Приоритет: Серверный прокси\n" +
           "- <i>Авто-управление активно, педрила</i>\n" +
           "──────────✧──────────\n" +
           "</blockquote>"
           
    return c.Edit(msg, &proxyKeyboard, telebot.ModeHTML)
})

b.bot.Handle(&btnProxyStatus, func(c telebot.Context) error {
    _ = c.Respond()
    status := b.client.GetStatusReport() 
    
    msg := fmt.Sprintf(
        "<blockquote>"+
        "──────────✧──────────\n"+
        "✧ <b>Статус системы</b>\n"+
        "%s\n"+
        "──────────✧──────────\n"+
        "</blockquote>",
        status,
    )
    return c.Edit(msg, &proxyKeyboard, telebot.ModeHTML)
})

b.bot.Handle("/proxy", func(c telebot.Context) error {
    _ = b.userService.SetState(int(c.Sender().ID), string(model.StateIdle))
    
    msg := "<blockquote>" +
           "──────────✧──────────\n" +
           "✧ <b>Управление трафиком</b>\n" +
           "- Выберите активный выход в РФ\n" +
           "- Текущая локация: Сербия (на самом деле не Сербия)\n" +
           "──────────✧──────────\n" +
           "</blockquote>"
           
    return c.Send(msg, &proxyKeyboard, telebot.ModeHTML)
})

	b.bot.Handle(&forcedNextDay, func(c telebot.Context) error {
		user, err := b.userService.GetUser(int(c.Sender().ID))
		if err != nil {
			return err
		}

		currentDateStr := user.Date
		if currentDateStr == "" {
			currentDateStr = time.Now().Format("2006-01-02")
		}

		date, err := time.Parse("2006-01-02", currentDateStr)
		if err != nil {
			date = time.Now()
		}

		daysToAdd := 1
		if strings.Contains(c.Callback().Data, "prev") {
			daysToAdd = -1
		}

		newDate := date.AddDate(0, 0, daysToAdd)
		newDateStr := newDate.Format("2006-01-02")
		_ = b.userService.SetDate(int(c.Sender().ID), newDateStr)

		schedule, err := b.botService.GetShedule(user.Query, newDateStr, user.SearchType)
		if err != nil || schedule == nil {
			if errors.Is(err, model.ErrScheduleNotFound) {
				return c.Edit(""+newDateStr+" Расписания нет. Возможно, праздничный или выходной день.", &forcedCall)
			}
			return c.Edit("На "+newDateStr+" расписание не найдено или произошла ошибка.", &forcedCall)
		}

		msgText := h.BuildScheduleMessage(schedule)
		return c.Edit(msgText, &telebot.SendOptions{
			ParseMode: telebot.ModeHTML,
		}, &forcedCall)
	})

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
	b.bot.Handle(&forcedCalendarCall, h.ForceCalendarCallHandler)
	b.bot.Handle(&calendarNavButton, h.HandleDateSelection)
	b.bot.Handle(&calendarSelectButton, h.HandleDateSelection)
	b.bot.Handle(telebot.OnText, h.DefaultHandler)

	b.FSMMiddleware.Register(groupSearchButton.Unique, h.GetScheduleHandler)
	b.FSMMiddleware.Register(teatcherSearchButton.Unique, h.GetScheduleHandler)
	b.FSMMiddleware.Register(roomSearchButton.Unique, h.GetScheduleHandler)
	b.FSMMiddleware.Register(string(model.StateSelectDate), h.HandleDateSelection)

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
