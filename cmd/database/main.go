package main

import (
	"fmt"

	"log"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/joho/godotenv"
)

func main() { // application binary to run database operations, like migrations
	if err := godotenv.Load(".env"); err != nil {
		// load environment variables from .env file
		log.Fatal(err)
	}

	db := database.GetDB()
	// if err != nil {
	// 	fmt.Printf("Failed to connect to database: %v\n", err)
	// 	return
	// }

	fmt.Println("Running database migrations, if any...")
	// run migrations
	models := []any{
		&models.User{},
		&models.Topic{},
		&models.Post{},
		&models.PostVote{},
		&models.TopicModerator{},
		&models.Permission{},
		&models.TopicModerator_Permission{},
		&models.Comment{},
		&models.CommentVote{},
		// &models.TopicBannedUser{},
		&models.RefreshToken{},
	}

	err := db.AutoMigrate(models...)
	if err != nil {
		fmt.Printf("Failed to run database migrations: %v\n", err)
		return
	}

	fmt.Println("Seeding...")
	seed(db)
}
