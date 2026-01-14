package middleware

import (
	"errors"
	"strings"

	"github.com/folada2007/sexy_rasp_bot/internal/domain/model"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/services"
	"gopkg.in/telebot.v4"
)

type FSMMiddleware struct {
	userService *services.UserService
	handlers    map[string]telebot.HandlerFunc
	logger      logger.Logger
}

func NewFMSMiddleware(userService *services.UserService, logger logger.Logger) *FSMMiddleware {
	return &FSMMiddleware{
		userService: userService,
		handlers:    make(map[string]telebot.HandlerFunc, 0),
		logger:      logger,
	}
}

func (m *FSMMiddleware) Register(state string, handler telebot.HandlerFunc) {
	m.logger.Info("register new handler with ", logger.Field{
		"state": state,
	})
	m.handlers[state] = handler
}

func (m *FSMMiddleware) Middleware(next telebot.HandlerFunc) telebot.HandlerFunc {
	return func(c telebot.Context) error {
		msg := c.Message()
		if msg != nil && strings.HasPrefix(msg.Text, "/") {
			return next(c)
		}

		if c.Callback() != nil {
			return next(c)
		}

		user, err := m.userService.GetUser(int(c.Sender().ID))
		if errors.Is(err, model.ErrUserNotFound) {
			return next(c)
		}

		m.logger.Info("user id is", logger.Field{
			"id":    user.Id,
			"state": user.State,
		})

		if err != nil {
			m.logger.Error("FSM middleware: failed to get user", logger.Field{
				"user_id": c.Sender().ID,
				"error":   err,
			})
			return next(c)
		}

		if handler, ok := m.handlers[string(user.State)]; ok {
			return handler(c)
		}

		return next(c)
	}
}
