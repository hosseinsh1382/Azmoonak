package model

import "gorm.io/gorm"

type Question struct {
	Model         gorm.Model `gorm:"embedded"`
	Text          string     `json:"text"`
	TimeInSeconds int        `json:"time_in_seconds"`
	Options       []Option   `json:"options" gorm:"foreignKey:QuestionID"`
	ExamID        uint       `json:"exam_id"`
}
