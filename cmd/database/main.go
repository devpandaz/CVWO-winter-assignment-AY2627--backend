package main

import (
	"fmt"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func main() { // application binary to run database operations, like migrations

	db, err := database.GetDB()
	if err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		return
	}

	fmt.Println("Running database migrations, if any...")
	// run migrations
	err = db.AutoMigrate(&models.User{}, &models.Topic{}, &models.Post{})
	if err != nil {
		fmt.Printf("Failed to run database migrations: %v\n", err)
		return
	}

	// techTopic := models.Topic{
	// 	Name:        "Tech",
	// 	DisplayName: "Tech display name",
	// 	Description: "tech description",
	// }
	// db.Create(&techTopic)
	// fmt.Println((techTopic.DisplayName))

	var user models.User
	result := db.Preload("Posts").First(&user)
	if result.Error == nil {
		fmt.Println(user.Name)
		fmt.Println(user.Posts)
	}
	// db.Model(&user).Association("Posts").Append([]models.Post{
	// 	{Title: "post 1", Body: "post body 1", TopicName: techTopic.Name},
	// })

}
