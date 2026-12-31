package models

import (
	"time"
)

type RefreshToken struct { // refresh tokens to renew access tokens
	ID        uint      `gorm:"primarykey"`
	CreatedAt time.Time `gorm:"not null;"`
	UpdatedAt time.Time `gorm:"not null;"`

	UserID uint `json:"userID" gorm:"not null;"`
	User   User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"` // belongs-to User

	TokenHash  string     `gorm:"unique; not null"`
	JTI        string     `gorm:"index; not null"`
	ExpiresAt  time.Time  `gorm:"index; not null"`
	RevokedAt  *time.Time `gorm:"index"` // nullable
	ReplacedBy *string    // new jti when rotated // nullable
	IP         string     `gorm:"not null;"`
	UserAgent  string     `gorm:"not null;"`
}
