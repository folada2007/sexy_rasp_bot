package handler

import (
	"fmt"
	"strings"

	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/dto"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/services"
	"gopkg.in/telebot.v4"
)

type Handler struct {
	logger      logger.Logger
	botServices *services.BotService
	bot         *telebot.Bot
}

func NewHandler(logger logger.Logger,
	botServices *services.BotService,
	bot *telebot.Bot) *Handler {
	return &Handler{
		logger:      logger,
		botServices: botServices,
		bot:         bot,
	}
}

func (h *Handler) StartHandler(c telebot.Context) error {
	msg := c.Message()

	if msg.Text == "" {
		return nil
	}

	c.Send(
		"<b>👋 Привет, это SexyRasp</b>\n\n"+
			"Здесь можно посмотреть актуальное расписание.\n"+
			"Напиши <b>группу</b> - и я покажу результаты.",
		telebot.ModeHTML,
	)

	return nil
}

func (h *Handler) GetScheduleHandler(c telebot.Context) error {
	msg := c.Message()
	if msg == nil {
		return nil
	}

	if msg.Text == "" {
		return nil
	}

	schedule, err := h.botServices.GetShedule(msg.Text, "2025-11-19")
	if err != nil {
		h.logger.Error("", logger.Field{"err": err})
		return c.Send("Произошла ошибка")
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
					}
				}
			}
		}
	}

	sb.WriteString(fmt.Sprintf("<blockquote>"+
		"<b>Расписание на %s | %s</b>"+
		"</blockquote>\n",
		schedule.Date.Format("02.01.2006"),
		schedule.Date.Weekday(),
	))

	for pairNum := range pairs {
		p := pairs[pairNum]

		sb.WriteString(fmt.Sprintf(
			"<blockquote>"+
				"⊱⋅ ───────── ✧ ───────── ⋅⊰\n"+
				"༒︎ <b>%d Пара</b> ༒︎\n"+
				"✦ Название: %s\n"+
				"✦ Преподаватель: %s\n"+
				"✦ Аудитория: %s\n"+
				"⊱⋅ ───────── ✧ ───────── ⋅⊰\n"+
				"</blockquote>",
			pairNum,
			p.Name,
			p.Teacher,
			p.Rooms,
		))
	}

	return c.Send(sb.String(), &telebot.SendOptions{
		ParseMode: telebot.ModeHTML,
	})
}
