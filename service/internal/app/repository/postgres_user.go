package repository

import (
	"errors"
	"fmt"
	"service/internal/app/business"
	"service/internal/model"

	"gorm.io/gorm"
)

type PostgresUserRepository struct {
	database *gorm.DB
}

func (p PostgresUserRepository) Add(user *model.User) error {
	result := p.database.Create(user)
	if result.Error != nil {
		return fmt.Errorf("error in PostgresUserRepository - Add:\n %w", result.Error)
	}
	return nil
}

func (p PostgresUserRepository) GetByUsername(s string) (*model.User, error) {
	var user model.User
	result := p.database.First(&user, "username = ?", s)
	if result.Error != nil {
		return nil, fmt.Errorf("error in PostgresUserRepository GetByUsername:\n %w", result.Error)
	}
	return &user, nil
}
	
func (p PostgresUserRepository) Update(id int, user *model.User) error {
	var u model.User

	result := p.database.Model(&u).First(&u, "id = ?", id).Updates(map[string]interface{}{
		"username": user.Username,
		"password": user.Password,
		"name":     user.Name})
	if result.Error != nil {
		return fmt.Errorf("error in PostgresUserRepository Update:\n %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.New("error in PostgresUserRepository Update:\n no rows affected")
	}
	return nil
}

func NewPostgresUserRepository(db *gorm.DB) business.UserRepository {
	return &PostgresUserRepository{
		database: db,
	}
}
