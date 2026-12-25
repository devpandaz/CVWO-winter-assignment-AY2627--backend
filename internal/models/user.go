package models

import (
	"fmt"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name             string    `json:"name" gorm:"uniqueIndex"` // username, changeable if unique
	Email            string    `json:"email" gorm:"unique"`
	Password         string    // hash
	Posts            []Post    `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Comments         []Comment `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	ModeratingTopics []Topic   `gorm:"many2many:topic_moderators;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	FollowedTopics   []Topic   `gorm:"many2many:topic_followers;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

func (user *User) Greet() string {
	return fmt.Sprintf("Hello, I am %s", user.Name)
}
