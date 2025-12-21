package repository

import (
	"stuudi/entity"

	"gorm.io/gorm"
)

type IUserRepository interface {
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) IUserRepository {
	return &UserRepository{
		db: db,
	}
}

func (u *UserRepository) CreateUser(tx *gorm.DB, user *entity.User) error {
	err := tx.Debug().Create(user).Error
	if err != nil {
		return err
	}

	return nil
}
