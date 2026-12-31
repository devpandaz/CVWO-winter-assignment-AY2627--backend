package models

import (
	"time"
)

type Topic struct {
	Name string `gorm:"primarykey" json:"name"` // like Reddit, only letters,numbers,underscores, unchangable once created. Can only change DisplayName

	DisplayName string `json:"displayName" gorm:"not null;"`
	Description string `json:"description" gorm:"not null;"`

	CreatedAt time.Time `json:"createdAt" gorm:"not null;"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"not null;"`

	Moderators []User `gorm:"many2many:topic_moderators;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"moderators"`

	Posts []Post `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"posts"`

	// Followers []User `gorm:"many2many:topic_followers;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"followers"`

	// BannedUsers []User `gorm:"many2many:topic__banned_users;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"bannedUsers"`
}

// type TopicFollower struct {
// 	TopicName string `gorm:"primaryKey"`
// 	UserID    uint   `gorm:"primaryKey"`

// 	CreatedAt time.Time `json:"createdAt"`
// 	UpdatedAt time.Time `json:"updatedAt"`
// }

// type TopicBannedUser struct {
// 	TopicName string `gorm:"primaryKey"`
// 	UserID    uint   `gorm:"primaryKey"`

// 	CreatedAt time.Time `json:"createdAt"`
// 	UpdatedAt time.Time `json:"updatedAt"`
// }

// func (TopicBannedUser) TableName() string {
// 	return "topic__banned_users"
// }

// includes computed fields beside Topic model fields
type RetrievedTopic struct {
	*Topic
	// FollowedByCurrentUser    bool         `json:"followedByCurrentUser"`
	ModerationsByCurrentUser []Permission `json:"moderationsByCurrentUser"`
}
