package database

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	// "github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	// "github.com/go-chi/render"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	*gorm.DB
}

func SetDBMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		db := GetDB()
		// if err != nil {
		// 	render.Render(w, r, api.ErrConnectDatabase)
		// 	return
		// }

		timeoutContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		ctx := context.WithValue(r.Context(), "DB", &Database{db.WithContext(timeoutContext)})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

var db *gorm.DB
var err error

func init() {
	if err := godotenv.Load(".env"); err != nil {
		// load environment variables from .env file
		log.Fatalln(err)
	}
	var dsn = os.Getenv("DSN")
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalln(err)
	}

	// == for many2many Join Tables ==
	db.SetupJoinTable(&models.Topic{}, "Moderators", &models.TopicModerator{})
	db.SetupJoinTable(&models.TopicModerator{}, "Permissions", &models.TopicModerator_Permission{})
	// db.SetupJoinTable(&models.Topic{}, "Followers", &models.TopicFollower{})
	// db.SetupJoinTable(&models.Topic{}, "BannedUsers", &models.TopicBannedUser{})

	db.SetupJoinTable(&models.User{}, "ModeratingTopics", &models.TopicModerator{})
	// db.SetupJoinTable(&models.User{}, "FollowedTopics", &models.TopicFollower{})
	// ===
}

func GetDB() *Database {
	return &Database{db}
}
