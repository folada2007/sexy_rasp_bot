package handler

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/folada2007/sexy_rasp_bot/internal/domain/group"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/model"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/dto"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/services"
	"gopkg.in/telebot.v4"
)

type Handler struct {
	logger           logger.Logger
	botServices      *services.BotService
	userService      *services.UserService
	bot              *telebot.Bot
	searchKeybord    *telebot.ReplyMarkup
	forcedCallButton *telebot.ReplyMarkup
	adminID          int64
}

func NewHandler(logger logger.Logger,
	botServices *services.BotService,
	bot *telebot.Bot,
	userService services.UserService,
	searchKeybord *telebot.ReplyMarkup,
	forcedCallButton *telebot.ReplyMarkup,
	adminID int64) *Handler {
	return &Handler{
		logger:           logger,
		botServices:      botServices,
		bot:              bot,
		userService:      &userService,
		searchKeybord:    searchKeybord,
		forcedCallButton: forcedCallButton,
		adminID:          adminID,
	}
}

func (h *Handler) DefaultHandler(c telebot.Context) error {
	return c.Send("Введите команду или нажмите кнопку.")
}

func (h *Handler) RegisterNewUser(c telebot.Context) error {
	h.userService.CreateNewUser(
		int(c.Sender().ID),
		c.Sender().Username,
		string(model.StateSelectSearchType),
		"")

	menuButton := buildDefaultMenuReplyButton()

	return c.Send("Регистрация окончена теперь снова въеби /start", menuButton)
}

func buildMenuReplyButtonWithRegistration() *telebot.ReplyMarkup {
	return &telebot.ReplyMarkup{
		ResizeKeyboard: true,
		ReplyKeyboard: [][]telebot.ReplyButton{
			{
				telebot.ReplyButton{
					Text: "/start",
				}, telebot.ReplyButton{
					Text: "/registration",
				},
			},
		},
	}
}

func buildDefaultMenuReplyButton() *telebot.ReplyMarkup {
	return &telebot.ReplyMarkup{
		ResizeKeyboard: true,
		ReplyKeyboard: [][]telebot.ReplyButton{
			{
				telebot.ReplyButton{
					Text: "/start",
				},
			},
		},
	}
}

func (h *Handler) StartHandler(c telebot.Context) error {
	user, err := h.userService.GetUser(int(c.Sender().ID))
	if errors.Is(err, model.ErrUserNotFound) {
		h.logger.Info("data:", logger.Field{
			"error": err,
		})

		menuButton := buildMenuReplyButtonWithRegistration()
		return c.Send("Нажмите на кнопку регистрации для продолжения", menuButton)
	}

	if err != nil && !errors.Is(err, model.ErrUserNotFound) {
		return c.Send("Произошла поломка папка уже решает")
	}

	if user != nil {
		if err := h.userService.SetState(user.Id, string(model.StateIdle)); err != nil {
			h.logger.Error("failed to reset state on /start", logger.Field{
				"user_id": c.Sender().ID,
				"error":   err,
			})
		}
	}

	return c.Send(
		"<b>SexyRasp Incorporated 𖠞 </b>\n\n"+
			"выберите что хотите найти из <b>списка ниже</b> \n",
		telebot.ModeHTML,
		h.searchKeybord,
	)
}

func (h *Handler) GetScheduleHandler(c telebot.Context) error {
	user, _ := h.userService.GetUser(int(c.Sender().ID))

	msg := c.Message()
	if msg == nil {
		return c.Send("message is nil")
	}

	if msg.Text == "/start" {
		_ = h.resetUserContext(int(c.Sender().ID))
		return h.StartHandler(c)
	}

	if strings.TrimSpace(msg.Text) == "" {
		return c.Send("Укажите корректное значение для поиска.")
	}

	if err := h.userService.SetQuery(user.Id, msg.Text); err != nil {
		h.logger.Error("failed to save user query", logger.Field{
			"user_id": user.Id,
			"error":   err,
		})
		return c.Send("Не удалось сохранить запрос, попробуйте снова.")
	}

	h.logger.Debug(msg.Text)

	exist, err := h.botServices.IsGroupValid(msg.Text, user.SearchType)
	if !exist && !errors.Is(err, model.ErrCaptcha) {
		switch user.SearchType {
		case model.StateInputRoom:
			return c.Send("Данный кабчик не обнаружен")
		case model.StateInputGroup:
			return c.Send("Такой группы тупа нет")
		case model.StateInputTeacher:
			return c.Send("Ну хз таких не знаю")
		}
	}

	if err := h.userService.SetState(user.Id, string(model.StateSelectDate)); err != nil {
		h.logger.Error("failed to switch user to select date", logger.Field{
			"user_id": user.Id,
			"error":   err,
		})
		return c.Send("Не удалось подготовить календарь, попробуйте снова.")
	}

	return h.sendCalendar(c, time.Now())
}

func (h *Handler) ForceCalendarCallHandler(c telebot.Context) error {

	return h.sendCalendar(c, time.Now())
}

func (h *Handler) HandleDateSelection(c telebot.Context) error {
	if c.Callback() == nil {
		if c.Message() != nil {
			text := strings.TrimSpace(c.Message().Text)
			userID := int(c.Sender().ID)

			if text == "/start" {
				_ = h.resetUserContext(userID)
				return h.StartHandler(c)
			}

			if text == "" {
				return c.Send("Укажите корректное значение для поиска.")
			}

			_ = h.resetUserContext(userID)
			if err := h.userService.SetQuery(userID, text); err != nil {
				h.logger.Error("failed to save user query", logger.Field{
					"user_id": userID,
					"error":   err,
				})
				return c.Send("Не удалось сохранить запрос, попробуйте снова.")
			}
			if err := h.userService.SetState(userID, string(model.StateSelectDate)); err != nil {
				h.logger.Error("failed to switch user to select date", logger.Field{
					"user_id": userID,
					"error":   err,
				})
				return c.Send("Не удалось подготовить календарь, попробуйте снова.")
			}
			return h.sendCalendar(c, time.Now())
		}

		return c.Send("Используйте кнопки ниже, чтобы выбрать дату.")
	}

	dataParts := strings.Split(c.Data(), "|")
	if len(dataParts) < 2 {
		return c.Send("Не удалось распознать дату, попробуйте снова.")
	}

	action := dataParts[0]
	value := dataParts[1]

	switch action {
	case "calendar_nav":
		monthTime, err := time.Parse("2006-01-02", value)
		if err != nil {
			return c.Send("Не удалось переключить месяц.")
		}
		markup := h.buildCalendarMarkup(monthTime)
		return c.Send("Выберите дату для расписания:", markup)
	case "calendar_select":
		_ = c.Respond()

		user, err := h.userService.GetUser(int(c.Sender().ID))
		if err != nil {
			_ = h.userService.SetState(int(c.Sender().ID), string(model.StateIdle))
			return c.Send("Не удалось получить данные пользователя.")
		}

		if user.SearchType == "" {
			user.SearchType = user.State
		}

		if err := h.userService.SetDate(user.Id, value); err != nil {
			h.logger.Error("failed to save selected date", logger.Field{
				"user_id": user.Id,
				"error":   err,
			})
			_ = h.resetUserContext(user.Id)
			return c.Send("Не удалось сохранить дату, попробуйте снова.")
		}

		schedule, err := h.botServices.GetShedule(user.Query, value, user.SearchType)

		if err != nil {

			if errors.Is(err, model.ErrCaptcha) {
				h.notifyAdminError(c, err)
				_ = h.resetUserContext(user.Id)
				_ = h.deleteCallbackMessage(c)
				return c.Send("Сайт расписаний требует капчу. Попробуйте позже.")
			}

			if errors.Is(err, model.ErrScheduleNotFound) {
				h.logger.Warn("test", logger.Field{
					"user_id": user.Id,
					"error":   err,
				})
				_ = h.resetUserContext(user.Id)
				_ = h.deleteCallbackMessage(c)
				return c.Send("Расписания нет. Возможно, праздничный или выходной день.", h.forcedCallButton)
			}

			h.logger.Error("", logger.Field{
				"err":    err,
				"chatId": c.Chat().ID,
			})

			h.notifyAdminError(c, err)

			_ = h.resetUserContext(user.Id)
			_ = h.deleteCallbackMessage(c)
			return c.Send("Произошла ошибка. Попробуйте повторить позже.")
		}

		_ = h.resetUserContext(user.Id)

		_ = h.deleteCallbackMessage(c)

		return c.Send(h.BuildScheduleMessage(schedule), &telebot.SendOptions{
			ParseMode: telebot.ModeHTML,
		}, h.forcedCallButton)
	default:
		return c.Send("Действие не поддерживается.")
	}
}

func (h *Handler) BuildScheduleMessage(schedule *model.Schedule) string {
	var sb strings.Builder

	pairs := make(map[float64]dto.PairInfo)
	for _, lesson := range schedule.Lessons {
		key := lesson.Pair

		switch schedule.Date.Weekday() {
		case time.Monday:
			lesson.SetMondeyTime()
		default:
			lesson.SetDefaultTime()
		}

		for _, room := range lesson.Rooms {
			for _, teatcher := range lesson.Teachers {
				if _, ok := pairs[key]; !ok {
					pairs[key] = dto.PairInfo{
						Time:    lesson.Time,
						Name:    lesson.Name,
						Rooms:   room,
						Teacher: teatcher,
						Zachet:  lesson.Zachet,
						Exam:    lesson.Exam,
					}
				}
			}

			h.logger.Debug("debug time", logger.Field{
				"time": lesson.Time,
			})
		}
	}

	keys := make([]float64, 0, len(pairs))

	for i := range pairs {
		keys = append(keys, i)
	}

	sort.Float64s(keys)

	sb.WriteString(fmt.Sprintf("<blockquote>"+
		"<b>Расписание на %s | %s</b>"+
		"</blockquote>\n",
		schedule.Date.Format("02.01.2006"),
		schedule.Date.Weekday(),
	))

	for _, v := range keys {
		p := pairs[v]

		smartPair := group.FormatFloat(v)

		qualifyingType := ""

		switch {
		case p.Exam > 0:
			qualifyingType = "[ЭКЗАМЕН]"
		case p.Zachet > 0:
			qualifyingType = "[ЗАЧЕТ]"
		default:
			qualifyingType = ""
		}

		sb.WriteString(fmt.Sprintf(
			"<blockquote>"+
				"──────────✧──────────\n"+
				"✧ <b>%s %s Пара 『%s』  </b>\n"+
				"- %s\n"+
				"- %s\n"+
				"- %s\n"+
				"──────────✧──────────\n"+
				"</blockquote>",
			qualifyingType, smartPair, p.Time, p.Name, p.Teacher, p.Rooms,
		))

	}

	return sb.String()
}

func (h *Handler) buildCalendarMarkup(current time.Time) *telebot.ReplyMarkup {
	markup := &telebot.ReplyMarkup{}
	rows := make([][]telebot.InlineButton, 0)
	current = time.Date(current.Year(), current.Month(), 1, 0, 0, 0, 0, current.Location())

	prevMonth := current.AddDate(0, -1, 0)
	nextMonth := current.AddDate(0, 1, 0)

	prev := telebot.InlineButton{
		Text:   "⇠",
		Unique: "calendar_nav",
		Data:   "calendar_nav|" + prevMonth.Format("2006-01-02"),
	}
	next := telebot.InlineButton{
		Text:   "⇢",
		Unique: "calendar_nav",
		Data:   "calendar_nav|" + nextMonth.Format("2006-01-02"),
	}
	title := telebot.InlineButton{
		Text:   current.Format("January 2006"),
		Unique: "calendar_title",
		Data:   "noop",
	}
	rows = append(rows, []telebot.InlineButton{prev, title, next})

	weekdays := []string{"Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"}
	var weekButtons []telebot.InlineButton
	for _, day := range weekdays {
		weekButtons = append(weekButtons, telebot.InlineButton{
			Text:   day,
			Unique: "calendar_title",
			Data:   "noop",
		})
	}
	rows = append(rows, weekButtons)

	firstWeekday := int(current.Weekday()+6) % 7
	daysInMonth := current.AddDate(0, 1, -1).Day()

	row := make([]telebot.InlineButton, 0, 7)
	for i := 0; i < firstWeekday; i++ {
		row = append(row, telebot.InlineButton{
			Text:   " ",
			Unique: "calendar_title",
			Data:   "noop",
		})
	}

	for day := 1; day <= daysInMonth; day++ {
		date := time.Date(current.Year(), current.Month(), day, 0, 0, 0, 0, current.Location())
		button := telebot.InlineButton{
			Text:   strconv.Itoa(day),
			Unique: "calendar_select",
			Data:   "calendar_select|" + date.Format("2006-01-02"),
		}
		row = append(row, button)

		if len(row) == 7 {
			rows = append(rows, row)
			row = make([]telebot.InlineButton, 0, 7)
		}
	}

	if len(row) > 0 {
		rows = append(rows, row)
	}

	today := telebot.InlineButton{
		Text:   "Сегодня",
		Unique: "calendar_select",
		Data:   "calendar_select|" + time.Now().Format("2006-01-02"),
	}
	rows = append(rows, []telebot.InlineButton{today})

	markup.InlineKeyboard = rows

	return markup
}

func (h *Handler) sendCalendar(c telebot.Context, current time.Time) error {
	return c.Send("Выберите дату для расписания:", h.buildCalendarMarkup(current))
}

func (h *Handler) deleteCallbackMessage(c telebot.Context) error {
	if c.Callback() == nil || c.Callback().Message == nil {
		return nil
	}
	return h.bot.Delete(c.Callback().Message)
}

func (h *Handler) notifyAdminError(c telebot.Context, err error) {
	if errors.Is(err, model.ErrCaptcha) {
		h.logger.Warn("captcha received from schedule api", logger.Field{
			"err":    err,
			"chatId": c.Chat().ID,
		})
	}

	h.logger.Error("error received from schedule api", logger.Field{
		"err":    err,
		"chatId": c.Chat().ID,
	})

	adminMsg := fmt.Sprintf(
		"<b>Ошибка в боте</b>\n\n"+
			"<b>Пользователь:</b> %s (@%s)\n"+
			"<b>Chat ID:</b> %d\n"+
			"<b>Сообщение:</b> %s\n"+
			"<b>Ошибка:</b> %v\n"+
			"<b>Время:</b> %s",
		c.Sender().FirstName,
		c.Sender().Username,
		c.Chat().ID,
		c.Message().Text,
		err.Error(),
		time.Now().Format("2006-01-02 15:04:05"))

	if _, sendErr := h.bot.Send(&telebot.User{ID: h.adminID}, adminMsg, telebot.ModeHTML); sendErr != nil {
		h.logger.Error("Не удалось отправить сообщение папке: ", logger.Field{
			"error": err,
		})
	}
}

func (h *Handler) resetUserContext(userID int) error {
	if err := h.userService.SetState(userID, string(model.StateIdle)); err != nil {
		h.logger.Error("failed to reset state", logger.Field{
			"user_id": userID,
			"error":   err,
		})
	}
	return nil
}
