package services

import (
	"fmt"

	"github.com/folada2007/sexy_rasp_bot/internal/domain/model"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/user"
)

type UserService struct {
	userRepository user.User
}

func NewUserService(userRepository user.User) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (us *UserService) CreateNewUser(id int, userName, state, date string) error {
	user := model.User{
		Id:       id,
		UserName: userName,
		State:    model.UserState(state),
		Date:     date,
	}

	if err := us.userRepository.AddNewUser(user); err != nil {
		return fmt.Errorf("error create new user %s", err)
	}
	return nil
}

func (us *UserService) SetState(id int, state string) error {
	if err := us.userRepository.SetUserState(id, model.UserState(state)); err != nil {
		return fmt.Errorf("set user state: %s", err)
	}
	return nil
}

func (us *UserService) GetUser(id int) (*model.User, error) {
	user, err := us.userRepository.GetUserInfo(id)
	if err != nil {
		return nil, err
	}
	return user, nil
}
