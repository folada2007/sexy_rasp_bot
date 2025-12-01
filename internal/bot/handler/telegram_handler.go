package handler

import (
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/folada2007/sexy_rasp_bot/internal/domain/model"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/dto"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/services"
	"gopkg.in/telebot.v4"
)

type Handler struct {
	logger        logger.Logger
	botServices   *services.BotService
	userService   *services.UserService
	bot           *telebot.Bot
	searchKeybord *telebot.ReplyMarkup
}

var (
	adminRecipient = &telebot.User{ID: 1364352350}
)

func NewHandler(logger logger.Logger,
	botServices *services.BotService,
	bot *telebot.Bot,
	userService services.UserService,
	searchKeybord *telebot.ReplyMarkup) *Handler {
	return &Handler{
		logger:        logger,
		botServices:   botServices,
		bot:           bot,
		userService:   &userService,
		searchKeybord: searchKeybord,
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

	return c.Send("Регистрация окончена теперь снова въеби /start")
}

func (h *Handler) StartHandler(c telebot.Context) error {

	menuButton := &telebot.ReplyMarkup{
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

	user, err := h.userService.GetUser(int(c.Sender().ID))
	if errors.Is(err, model.ErrUserNotFound) {
		h.logger.Info("data:", logger.Field{
			"error": err,
		})
		return c.Send("Нажмите на кнопку регистрации для продолжения", menuButton)
	}
	if err != nil && !errors.Is(err, model.ErrUserNotFound) {
		return c.Send("Произошла поломка папка уже решает")
	}

	h.userService.SetState(user.Id, string(model.StateIdle))

	return c.Send(
		"<b>Привет, это SexyRasp</b>\n\n"+
			"Здесь можно посмотреть актуальное расписание.\n"+
			"Напиши <b>группу</b> - и я покажу результаты.",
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
		h.userService.SetState(int(c.Sender().ID), string(model.StateIdle))
	}

	h.logger.Info("ищу расписание группы", logger.Field{
		"group": msg.Text,
	})

	schedule, err := h.botServices.GetShedule(msg.Text, "2025-11-25", user.State)
	if err != nil {
		h.logger.Error("", logger.Field{
			"err":    err,
			"chatId": c.Chat().ID,
		})

		adminMsg := fmt.Sprintf(
			"**Ошибка в боте**\n\n"+
				"**Пользователь:** %s (@%s)\n"+
				"**Chat ID:** %d\n"+
				"**Сообщение:** %s\n"+
				"**Ошибка:** %v\n"+
				"**Время:** %s",
			c.Sender().FirstName,
			c.Sender().Username,
			c.Chat().ID,
			c.Text(),
			err,
			time.Now().Format("2006-01-02 15:04:05"))

		if _, sendErr := h.bot.Send(adminRecipient, adminMsg, telebot.ModeMarkdown); sendErr != nil {
			log.Printf("Не удалось отправить сообщение папке: %v", sendErr)
		}
		return c.Send("проверьте правильность указанных вами данных или попробуйте надругаться над кем то")
	}

	var sb strings.Builder

	pairs := make(map[int]dto.PairInfo)

	for _, lesson := range schedule.Lessons {
		key := lesson.Pair

		for _, room := range lesson.Rooms {
			for _, teatcher := range lesson.Teachers {
				if _, ok := pairs[key]; !ok {
					pairs[key] = dto.PairInfo{
						Name:    lesson.Name,
						Rooms:   room,
						Teacher: teatcher,
						Zachet:  lesson.Zachet,
						Exam:    lesson.Exam,
					}
				}
			}
		}
	}

	keys := make([]int, 0, len(pairs))

	for i := range pairs {
		keys = append(keys, i)
	}

	sort.Ints(keys)

	sb.WriteString(fmt.Sprintf("<blockquote>"+
		"<b>Расписание на %s | %s</b>"+
		"</blockquote>\n",
		schedule.Date.Format("02.01.2006"),
		schedule.Date.Weekday(),
	))

	for _, v := range keys {
		p := pairs[v]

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
				"✧ <b>%s %d Пара</b>\n"+
				"- %s\n"+
				"- %s\n"+
				"- %s\n"+
				"──────────✧──────────\n"+
				"</blockquote>",
			qualifyingType, v, p.Name, p.Teacher, p.Rooms,
		))

	}

	h.userService.SetState(user.Id, string(model.StateIdle))

	return c.Send(sb.String(), &telebot.SendOptions{
		ParseMode: telebot.ModeHTML,
	})
}
