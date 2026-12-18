package models

import (
	"time"

	"gorm.io/gorm"
)

type RefreshToken struct { // refresh tokens to renew access tokens
	gorm.Model

	UserID uint `json:"userID"`
	User   User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"` // belongs-to User

	TokenHash  string     `gorm:"unique"`
	JTI        string     `gorm:"index"`
	ExpiresAt  time.Time  `gorm:"index"`
	RevokedAt  *time.Time `gorm:"index"`
	ReplacedBy *string    // new jti when rotated
	IP         string
	UserAgent  string
}
