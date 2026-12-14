package models

import (
	"gorm.io/gorm"
)

type Post struct {
	gorm.Model

	Title   string
	Body    string
	Upvotes int `gorm:"default:0;"`

	TopicName string
	UserID    uint
}
