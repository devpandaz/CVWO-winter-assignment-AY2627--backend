package models

import (
	"time"

	"gorm.io/gorm"
)

type Topic struct {
	Name string `gorm:"primarykey" json:"name"` // like Reddit, unchangable once created. Can only change DisplayName

	DisplayName string `json:"displayName"`
	Description string `json:"description"`

	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`

	Posts []Post `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"posts"`
}
