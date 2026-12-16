package models

import "gorm.io/gorm"

type Comment struct {
	gorm.Model

	Path string `json:"path" gorm:"type:ltree;"`

	Body    string `json:"body"`
	Upvotes int    `gorm:"default:0;" json:"upvotes"`

	Pinned bool `gorm:"default:false;"`

	UserID uint `json:"userID"`
	PostID uint `json:"postID"`
}
