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
		Id:         id,
		UserName:   userName,
		State:      model.UserState(state),
		SearchType: model.UserState(state),
		Query:      "",
		Date:       date,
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

func (us *UserService) SetStateAndType(id int, state, searchType string) error {
	if err := us.userRepository.SetUserStateAndType(id, model.UserState(state), model.UserState(searchType)); err != nil {
		return fmt.Errorf("set user state and type: %s", err)
	}
	return nil
}

func (us *UserService) SetQuery(id int, query string) error {
	if err := us.userRepository.SetUserQuery(id, query); err != nil {
		return fmt.Errorf("set user query: %s", err)
	}
	return nil
}

func (us *UserService) SetDate(id int, date string) error {
	if err := us.userRepository.SetUserDate(id, date); err != nil {
		return fmt.Errorf("set user date: %s", err)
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
