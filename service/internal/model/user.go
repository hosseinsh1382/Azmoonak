package model

type User struct {
	ID       int `json:"id" gorm:"primary_key;autoincrement"`
	Name     string
	Username string
	Password []byte
}
