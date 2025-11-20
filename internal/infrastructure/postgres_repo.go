package infrastructure

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"test/internal/domain/model"
)

type UserRepository struct {
	db *gorm.DB
}

func (r *UserRepository) CreateOrUpdateUser(user *model.User) error {

	return r.db.Where(model.User{ID: user.ID}).Assign(user).FirstOrCreate(user).Error
}

func NewUserRepository(dsn string) (*UserRepository, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}
	err = db.AutoMigrate(&model.User{}, &model.Address{})
	if err != nil {
		return nil, fmt.Errorf("auto migration failed: %w", err)
	}
	log.Println("Database migrated successfully")

	return &UserRepository{db: db}, nil
}

func (r *UserRepository) CreateUser(user *model.User) error {
	if err := r.db.Create(user).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

func (r *UserRepository) CreateAddresses(addresses []model.Address) error {
	if err := r.db.Create(&addresses).Error; err != nil {
		return fmt.Errorf("failed to create addresses: %w", err)
	}
	return nil
}

func (r *UserRepository) GetUserByID(userID uint, user *model.User) error {
	return r.db.Preload("Addresses").First(user, userID).Error
}

func (r *UserRepository) GetAddressesByUserID(userID uint, addresses *[]model.Address) error {
	return r.db.Where("user_id = ?", userID).Find(addresses).Error
}
func (r *UserRepository) DB() *gorm.DB {
	return r.db
}
