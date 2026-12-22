package main

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func seed(db *database.Database) {

	db.Transaction(func(tx *gorm.DB) error {
		moderatorPermissions := []*models.Permission{
			{Name: "Everything", Description: "Full access including the ability to manage moderator access and permissions. "},
			{Name: "Followers", Description: "Remove and ban followers. "},
			{Name: "Config", Description: "Manage topic look and feel. "},
			{Name: "Posts & Comments", Description: "Take action on content. "},
		}
		tx.Create(moderatorPermissions) // pass a slice to insert multiple row

		techTopic := models.Topic{
			Name:        "Tech",
			DisplayName: "Tech display name",
			Description: "tech description",
		}
		tx.Create(&techTopic)

		hash, _ := bcrypt.GenerateFromPassword([]byte("12345678"), 10)
		user := models.User{
			Name:     "Jack",
			Email:    "superjackxh@gmail.com",
			Password: string(hash),
		}
		tx.Create(&user)

		tx.Create(&models.TopicModerator{
			TopicName:   "Tech",
			UserID:      1,
			Permissions: []models.Permission{{ID: 1}},
		})

		tx.Model(&user).Association("Posts").Append([]models.Post{
			{Title: "post 1", Body: "post body 1", TopicName: techTopic.Name},
		})

		tx.Model(&models.Post{ID: 1}).Association("Comments").Append([]models.Comment{
			{Body: "comment 1", Path: "", UserID: 1},
			{Body: "nested comment 1", Path: "1", UserID: 1},
			{Body: "nested nested comment 1", Path: "1.2", UserID: 1},
			{Body: "nested nested comment 2", Path: "1.2", UserID: 1},
		})
		return nil
	})
}
