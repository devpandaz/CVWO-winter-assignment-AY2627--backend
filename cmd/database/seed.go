package main

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"

	// "golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func seed(db *database.Database) {
	// db.Model(&models.Post{ID: 2}).Association("Comments").Append([]models.Comment{
	// 	{Body: "comment 1", Path: "", UserID: 2},
	// 	{Body: "nested comment 1", Path: "5", UserID: 2},
	// 	{Body: "nested nested comment 1", Path: "5.6", UserID: 2},
	// 	{Body: "nested nested comment 2", Path: "5.6", UserID: 2},
	// })
	// return

	db.Transaction(func(tx *gorm.DB) error {
		moderatorPermissions := []*models.Permission{
			{Name: "Everything", Description: "Full access including the ability to manage moderator access and permissions. "},
			{Name: "Config", Description: "Manage topic look and feel. "},
			{Name: "Posts & Comments", Description: "Take action on content. "},
		}
		tx.Create(moderatorPermissions) // pass a slice to insert multiple row

		// techTopic := models.Topic{
		// 	Name:        "Tech",
		// 	DisplayName: "Tech display name",
		// 	Description: "tech description",
		// }
		// tx.Create(&techTopic)

		// sportTopic := models.Topic{
		// 	Name:        "spoRT",
		// 	DisplayName: "sport display name",
		// 	Description: "sport description",
		// }
		// tx.Create(&sportTopic)

		// hash, _ := bcrypt.GenerateFromPassword([]byte("12345678"), 10)
		// user1 := models.User{
		// 	Name:     "Jack",
		// 	Email:    "superjackxh@gmail.com",
		// 	Password: string(hash),
		// }
		// tx.Create(&user1)
		// user2 := models.User{
		// 	Name:     "thoMAS",
		// 	Email:    "thomas@gmail.com",
		// 	Password: string(hash),
		// }
		// tx.Create(&user2)

		// tx.Create(&models.TopicModerator{
		// 	TopicName:   techTopic.Name,
		// 	UserID:      user1.ID,
		// 	Permissions: []models.Permission{{ID: 1}},
		// })
		// tx.Create(&models.TopicModerator{
		// 	TopicName:   techTopic.Name,
		// 	UserID:      user2.ID,
		// 	Permissions: []models.Permission{{ID: 2}, {ID: 3}},
		// })
		// tx.Create(&models.TopicModerator{
		// 	TopicName:   sportTopic.Name,
		// 	UserID:      user2.ID,
		// 	Permissions: []models.Permission{{ID: 1}},
		// })

		// tx.Model(&user1).Association("Posts").Append([]models.Post{
		// 	{Title: "post 1", Body: "post body 1", TopicName: techTopic.Name},
		// })

		// tx.Model(&models.Post{ID: 1}).Association("Comments").Append([]models.Comment{
		// 	{Body: "comment 1", Path: "", UserID: &user1.ID},
		// 	{Body: "nested comment 1", Path: "1", UserID: &user1.ID},
		// 	{Body: "nested nested comment 1", Path: "1.2", UserID: &user1.ID},
		// 	{Body: "nested nested comment 2", Path: "1.2", UserID: &user1.ID},
		// })
		return nil
	})
}
