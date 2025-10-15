package business

import (
	"errors"
	"fmt"
	"service/internal/app/handler"
	"service/internal/model"

	"golang.org/x/crypto/bcrypt"
)

type DefaultAuthenticationService struct {
	userRepository UserRepository
	tokenGenerator TokenGenerator
}

type TokenGenerator interface {
	GenerateToken(user *model.User) (string, error)
}

func NewAuthenticationService(r UserRepository, t TokenGenerator) handler.AuthenticationService {
	return &DefaultAuthenticationService{
		userRepository: r,
		tokenGenerator: t,
	}
}

func (d DefaultAuthenticationService) Login(username, password string) (string, error) {
	user, err := d.userRepository.GetByUsername(username)
	if err != nil {
		return "", fmt.Errorf("error in authentication service - login:\n %w", err)
	}
	if user == nil {
		return "", errors.New("user not found")
	}
	err = bcrypt.CompareHashAndPassword(user.Password, []byte(password))
	if err != nil {
		return "", errors.New("incorrect password")
	}
	token, err := d.tokenGenerator.GenerateToken(user)
	if err != nil {
		return "", fmt.Errorf("error in authentication service - login:\n %w", err)
	}
	return token, nil
}

func (d DefaultAuthenticationService) SignUp(user *model.User) (string, error) {
	err := d.userRepository.Add(user)
	if err != nil {
		return "", fmt.Errorf("error in authentication service - signup:\n %w", err)
	}
	token, err := d.tokenGenerator.GenerateToken(user)
	if err != nil {
		return "", fmt.Errorf("error in authentication service - signup:\n %w", err)
	}
	return token, nil
}
