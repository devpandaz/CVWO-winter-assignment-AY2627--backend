package models

import "time"

type Comment struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Path string `json:"path" gorm:"type:ltree;"`

	Body    string `json:"body"`
	Upvotes int    `gorm:"default:0;" json:"upvotes"`

	// Pinned bool `gorm:"default:false;"`

	UserID *uint `json:"userID"`                                                     // nullable, as we show [deleted] for deleted INDIVIDUAL post
	User   User  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"user"` // belongs-to User
	// deleting a user will still preserve its comments, at frontend we show [deleted]

	PostID uint `json:"postID"`
	Post   Post `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"post"` // belongs-to Post

	CommentVotes []CommentVote `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

type CommentVote struct {
	UserID uint `gorm:"primaryKey"`

	CommentID uint `gorm:"primaryKey"`

	Upvote bool

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// includes computed fields beside Comment model fields
type RetrievedComment struct {
	*Comment
	Topic                *RetrievedTopic     `json:"topic"`
	UpvotedByCurrentUser *bool               `json:"upvotedByCurrentUser"` // true for up, false for down, or nil for neither (didnt vote)
	Replies              []*RetrievedComment `json:"replies"`
}
