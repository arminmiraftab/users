package service

import (
	"errors"
	"test/internal/domain/model"
)

type UserService struct{}

func NewUserService() *UserService {
	return &UserService{}
}

func (us *UserService) ValidateUser(user *model.InputUser) error {
	if user.Name == "" {
		return errors.New("نام کاربر خالی است")
	}
	if user.Email == "" {
		return errors.New("ایمیل کاربر خالی است")
	}

	return nil
}
