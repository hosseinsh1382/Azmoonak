package model

import (
	"gorm.io/gorm"
)

type Exam struct {
	Model       gorm.Model `gorm:"embedded"`
	Title       string
	Description string
	OwnerID     uint
	Owner       User       `gorm:"foreignKey:OwnerID"`
	Questions   []Question `gorm:"foreignKey:ExamID"`
}
