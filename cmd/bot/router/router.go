package router

import (
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo"
)

type Router struct {
	logger               repo.Logger
	sheduleAPIRepository repo.Shedule
}

func NewRouter(logger repo.Logger, sheduleAPIRepository repo.Shedule) *Router {
	return &Router{
		logger:               logger,
		sheduleAPIRepository: sheduleAPIRepository,
	}
}