package models

import (
	"time"

	"gorm.io/gorm"
)

type Post struct {
	gorm.Model

	Title   string `json:"title"`
	Body    string `json:"body"`
	Upvotes int    `gorm:"default:0;" json:"upvotes"`

	TopicName string `json:"topicName"`
	UserID    uint   `json:"userID"`

	Comments []Comment `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

type PostVote struct {
	UserID uint `gorm:"primaryKey"`
	PostID int  `gorm:"primaryKey"`
	Upvote bool

	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}
