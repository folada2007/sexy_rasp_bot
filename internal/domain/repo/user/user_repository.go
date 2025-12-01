package user

import "github.com/folada2007/sexy_rasp_bot/internal/domain/model"

type User interface {
	AddNewUser(user model.User) error
	GetUserInfo(id int) (*model.User, error)
	SetUserState(id int, state model.UserState) error
}
