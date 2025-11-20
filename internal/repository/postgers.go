package repository

import (
	"errors"
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	entity "test/internal/domain/model"
)

type PostgresRepo struct {
	db *gorm.DB
}

func NewPostgresRepo(dsn string) (*PostgresRepo, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}
	if err = db.AutoMigrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate postgres: %w", err)
	}
	return &PostgresRepo{db: db}, nil
}
func (r *PostgresRepo) DB() *gorm.DB {
	return r.db
}
func (r *PostgresRepo) Close() error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql DB from gorm: %w", err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("failed to close postgres connection: %w", err)
	}
	return nil
}
func (r *PostgresRepo) CreateAddresses(addr []entity.Address) error {
	if len(addr) == 0 {
		return nil
	}
	if err := r.db.Create(&addr).Error; err != nil {
		return fmt.Errorf("failed to create addresses: %w", err)
	}
	return nil

}
func (r *PostgresRepo) CreateOrUpdateUser(u *entity.User) error {
	if u == nil {
		return errors.New("user is nil")
	}
	return r.db.Where(entity.User{ID: u.ID}).Assign(u).FirstOrCreate(u).Error
}
