package middleware

import (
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
		"state":   state,
	})
	m.handlers[state] = handler
}

func (m *FSMMiddleware) Middleware(next telebot.HandlerFunc) telebot.HandlerFunc {
	return func(c telebot.Context) error {
		user_name := c.Sender().Username

		state, err := m.userService.GetState(user_name)
		if err != nil {
			state = model.StateIdle
		}

		if handler, ok := m.handlers[string(state)]; ok {
			return handler(c)
		}

		return next(c)
	}
}
