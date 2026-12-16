package models

import (
	"time"

	"gorm.io/gorm"
)

type TopicModerator struct {
	TopicName string `gorm:"primaryKey"`
	UserID    int    `gorm:"primaryKey"`

	Permissions []Permission `gorm:"many2many:topic_moderator__permissions;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}

type Permission struct {
	ID          uint   `gorm:"primarykey"`
	Name        string `gorm:"uniqueIndex"`
	Description string
}
