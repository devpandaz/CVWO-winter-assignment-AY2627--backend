package models

import (
	"fmt"

	"time"
)

type User struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Name             string    `json:"name" gorm:"uniqueIndex"` // username, changeable if unique
	Email            string    `json:"email" gorm:"unique"`
	Password         string    // hash
	Posts            []Post    `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Comments         []Comment `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	ModeratingTopics []Topic   `gorm:"many2many:topic_moderators;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	FollowedTopics   []Topic   `gorm:"many2many:topic_followers;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

func (user *User) Greet() string {
	return fmt.Sprintf("Hello, I am %s", user.Name)
}
