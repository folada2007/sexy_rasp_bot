package repo

import "github.com/folada2007/sexy_rasp_bot/internal/domain/model"

type Shedule interface {
	FindByGroupId(id int, date string) (*model.Schedule, error)
	// FindByTeacherId(id int)(*[]model.Lesson, error)
	GetGroupId(group string) (int,error)
	// GetTeacherId(name string) (int, error)
}
