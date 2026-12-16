package models

import (
	"time"

	"gorm.io/gorm"
)

type Topic struct {
	Name string `gorm:"primarykey" json:"name"` // like Reddit, only letters,numbers,underscores, unchangable once created. Can only change DisplayName

	DisplayName string `json:"displayName"`
	Description string `json:"description"`

	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`

	Moderators []User `gorm:"many2many:topic_moderators;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"moderators"`

	Posts       []Post `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"posts"`
	Followers   []User `gorm:"many2many:topic_followers;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"followers"`
	BannedUsers []User `gorm:"many2many:topic__banned_users;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"bannedUsers"`
}

type TopicFollower struct {
	TopicName string `gorm:"primaryKey"`
	UserID    int    `gorm:"primaryKey"`

	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}

type TopicBannedUser struct {
	TopicName string `gorm:"primaryKey"`
	UserID    int    `gorm:"primaryKey"`

	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}

func (TopicBannedUser) TableName() string {
	return "topic__banned_users"
}
