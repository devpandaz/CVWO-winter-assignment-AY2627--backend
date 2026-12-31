package models

import (
	"time"
)

type TopicModerator struct {
	TopicName string `gorm:"primaryKey"`
	Topic     Topic  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"topic"` // belongs-to Topic

	UserID uint `gorm:"primaryKey"`
	User   User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user"` // belongs-to User

	Permissions []Permission `gorm:"many2many:topic_moderator__permissions;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"permissions"`

	CreatedAt time.Time `json:"createdAt" gorm:"not null;"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"not null;"`
}

type Permission struct {
	ID          uint   `gorm:"primarykey" json:"id"`
	Name        string `gorm:"uniqueIndex; not null" json:"name"`
	Description string `json:"description" gorm:"not null;"`
}

type TopicModerator_Permission struct {
	TopicName    string `gorm:"primaryKey;column:topic_moderator_topic_name"`
	UserID       uint   `gorm:"primaryKey;column:topic_moderator_user_id"`
	PermissionID uint   `gorm:"primaryKey;column:permission_id"`
}

func (TopicModerator_Permission) TableName() string {
	return "topic_moderator__permissions"
}
