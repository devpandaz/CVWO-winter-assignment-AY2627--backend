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
	ID          uint   `gorm:"primarykey" json:"id"`
	Name        string `gorm:"uniqueIndex" json:"name"`
	Description string `json:"description"`
}

type TopicModerator_Permission struct {
	TopicName    string `gorm:"primaryKey;column:topic_moderator_topic_name"`
	UserID       uint   `gorm:"primaryKey;column:topic_moderator_user_id"`
	PermissionID uint   `gorm:"primaryKey;column:permission_id"`
}

func (TopicModerator_Permission) TableName() string {
	return "topic_moderator__permissions"
}

type RetrievedTopicModerator struct {
	User        User         `json:"user"`
	Permissions []Permission `json:"permissions"`
}
