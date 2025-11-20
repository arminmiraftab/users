package domain

import "test/internal/domain/model"

type UserRepository interface {
	CreateUser(user *model.User) error
	CreateAddresses(addresses []model.Address) error
	GetUserByID(userID uint, user *model.User) error
	GetAddressesByUserID(userID uint, addresses *[]model.Address) error
}
