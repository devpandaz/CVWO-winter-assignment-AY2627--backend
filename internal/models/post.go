package models

import (
	"time"
)

type Post struct {
	ID        uint      `gorm:"primarykey"`
	CreatedAt time.Time `gorm:"not null;"`
	UpdatedAt time.Time `gorm:"not null;"`

	Title   string `json:"title" gorm:"not null;"`
	Body    string `json:"body" gorm:"not null;"`
	Upvotes int    `gorm:"default:0; not null" json:"upvotes"`

	TopicName string `json:"topicName" gorm:"not null;"`
	Topic     Topic  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"topic"` // belongs-to Topic

	UserID *uint `json:"userID"`                                                     // nullable, as we show [deleted] for deleted INDIVIDUAL post
	User   User  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"user"` // belongs-to User

	Comments  []Comment  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	PostVotes []PostVote `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

type PostVote struct {
	UserID uint `gorm:"primaryKey"`

	PostID uint `gorm:"primaryKey"`

	Upvote bool `gorm:"not null;"`

	CreatedAt time.Time `json:"createdAt" gorm:"not null;"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"not null;"`
}

// includes computed fields beside Post model fields
type RetrievedPost struct {
	*Post
	Topic                *RetrievedTopic `json:"topic"`
	UpvotedByCurrentUser *bool           `json:"upvotedByCurrentUser"` // true for up, false for down, or nil for neither (didnt vote)
}
