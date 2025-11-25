package handler

import (
	"fmt"
	"sort"
	"strings"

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

func (h *Handler) StartHandler(c telebot.Context) error {
	msg := c.Message()

	if msg.Text == "" {
		return nil
	}

	user_id := c.Sender().ID
	user_name := c.Sender().Username

	h.userService.SetState(int(user_id), user_name, string(model.StateSelectSearchType))

	return c.Send(
		"<b>Привет, это SexyRasp</b>\n\n"+
			"Здесь можно посмотреть актуальное расписание.\n"+
			"Напиши <b>группу</b> - и я покажу результаты.",
		telebot.ModeHTML,
		h.searchKeybord,
	)
}

func (h *Handler) GetScheduleHandler(c telebot.Context) error {

	msg := c.Message()
	if msg == nil {
		return c.Send("message is nil")
	}

	if msg.Text == "" {
		return c.Send("отправьте не пустой запрос")
	}

	h.logger.Info("ищу расписание группы", logger.Field{
		"group": msg.Text,
	})

	user_id := c.Sender().ID
	user_name := c.Sender().Username
	state, _ := h.userService.GetState(user_name)

	schedule, err := h.botServices.GetShedule(msg.Text, "2025-11-25", state)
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

	h.userService.SetState(int(user_id), user_name, string(model.StateIdle))

	return c.Send(sb.String(), &telebot.SendOptions{
		ParseMode: telebot.ModeHTML,
	})
}
