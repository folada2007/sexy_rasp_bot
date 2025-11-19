package router

import (
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
)

type Router struct {
	logger logger.Logger
}

func NewRouter(logger logger.Logger) *Router {
	return &Router{
		logger: logger,
	}
}




