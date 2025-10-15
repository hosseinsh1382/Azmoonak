package business

import (
	"service/internal/model"
)

type UserRepository interface {
	Add(*model.User) error
	GetByUsername(string) (*model.User, error)
	Update(int, *model.User) error
	/*GetAll() ([]*model.User, error)
	Delete(int) error*/
}
