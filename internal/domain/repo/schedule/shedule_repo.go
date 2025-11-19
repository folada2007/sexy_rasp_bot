package schedule

import "github.com/folada2007/sexy_rasp_bot/internal/domain/model"

type Schedule interface {
	FindByGroupId(id int, date string) (*model.Schedule, error)
	GetGroupId(group string) (int, error)
	// FindByTeacherId(id int)(*[]model.Lesson, error)
	// GetTeacherId(name string) (int, error)
}
