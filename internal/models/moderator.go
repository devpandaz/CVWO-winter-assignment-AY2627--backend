package models

import (
	"time"
)

type TopicModerator struct {
	TopicName string `gorm:"primaryKey"`
	UserID    uint   `gorm:"primaryKey"`

	Permissions []Permission `gorm:"many2many:topic_moderator__permissions;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Permission struct {
	ID          uint   `gorm:"primarykey"`
	Name        string `gorm:"uniqueIndex" json:"name"`
	Description string
}

type RetrievedTopicModerator struct {
	User        User         `json:"user"`
	Permissions []Permission `json:"permissions"`
}
