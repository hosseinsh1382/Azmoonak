package model

import (
	"gorm.io/gorm"
)

type exam struct {
	Model       gorm.Model `gorm:"embedded"`
	Title       string
	Description string
	OwnerID     uint
	Owner       user `gorm:"foreignKey:OwnerID"`
}
