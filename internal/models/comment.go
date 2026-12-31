package models

import "time"

type Comment struct {
	ID        uint      `gorm:"primarykey"`
	CreatedAt time.Time `gorm:"not null;"`
	UpdatedAt time.Time `gorm:"not null;"`

	Path string `json:"path" gorm:"type:ltree; not null"`

	Body    string `json:"body" gorm:"not null;"`
	Upvotes int    `gorm:"default:0; not null" json:"upvotes"`

	// Pinned bool `gorm:"default:false;"`

	UserID *uint `json:"userID"`                                                     // nullable, as we show [deleted] for deleted INDIVIDUAL post
	User   User  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"user"` // belongs-to User
	// deleting a user will still preserve its comments, at frontend we show [deleted]

	PostID uint `json:"postID" gorm:"not null;"`
	Post   Post `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"post"` // belongs-to Post

	CommentVotes []CommentVote `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

type CommentVote struct {
	UserID uint `gorm:"primaryKey"`

	CommentID uint `gorm:"primaryKey"`

	Upvote bool `gorm:"not null;"`

	CreatedAt time.Time `json:"createdAt" gorm:"not null;"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"not null;"`
}

// includes computed fields beside Comment model fields
type RetrievedComment struct {
	*Comment
	Topic                *RetrievedTopic     `json:"topic"`
	UpvotedByCurrentUser *bool               `json:"upvotedByCurrentUser"` // true for up, false for down, or nil for neither (didnt vote)
	Replies              []*RetrievedComment `json:"replies"`
}
