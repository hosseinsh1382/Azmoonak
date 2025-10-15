package handler

import "service/internal/model"

type AuthenticationService interface {
	Login(username, password string) (string, error)
	SignUp(user *model.User) (string, error)
}
