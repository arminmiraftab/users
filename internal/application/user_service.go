package application

import (
	"test/internal/domain"
	"test/internal/domain/model"
	"test/internal/domain/service"
)

type UserUsecase struct {
	userRepo domain.UserRepository
	userSvc  service.UserService
}

func NewUserUsecase(userRepo domain.UserRepository, userSvc service.UserService) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
		userSvc:  userSvc,
	}
}

func (uc *UserUsecase) CreateUser(user *model.User) error {
	userVal := &model.InputUser{ID: user.ID, Name: user.Name, Email: user.Email}
	if err := uc.userSvc.ValidateUser(userVal); err != nil {
		return err
	}

	if err := uc.userRepo.CreateUser(user); err != nil {
		return err
	}

	if len(user.Addresses) > 0 {
		var addrs []model.Address
		for _, a := range user.Addresses {
			addrs = append(addrs, model.Address{
				ID:      a.ID,
				UserID:  user.ID,
				Address: a.Address,
			})
		}
		if err := uc.userRepo.CreateAddresses(user.Addresses); err != nil {
			return err
		}
	}

	return nil
}

func (uc *UserUsecase) GetUserByID(userID uint) (*model.User, error) {
	var user model.User
	if err := uc.userRepo.GetUserByID(userID, &user); err != nil {
		return nil, err
	}

	if err := uc.userRepo.GetAddressesByUserID(userID, &user.Addresses); err != nil {
		return nil, err
	}

	return &user, nil
}
