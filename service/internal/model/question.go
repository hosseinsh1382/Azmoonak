package model

import "gorm.io/gorm"

type question struct {
	Model         gorm.Model `gorm:"embedded"`
	Text          string     `json:"text"`
	TimeInSeconds int        `json:"time_in_seconds"`
	Options       []option   `json:"options" gorm:"foreignKey:QuestionID"`
}
