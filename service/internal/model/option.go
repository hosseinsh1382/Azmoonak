package model

import (
	"gorm.io/gorm"
)

type option struct {
	Model      gorm.Model `gorm:"embedded"`
	Text       string     `json:"text"`
	IsCorrect  bool       `json:"is_correct"`
	QuestionID uint       `json:"question_id"`
	IsDeleted  bool       `json:"is_deleted"`
}
