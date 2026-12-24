package posts

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func CreatePost(db *database.Database, topic *models.RetrievedTopic, uid uint, payload *payloads.CreatePostRequest) (*models.Post, error) {
	newPost := models.Post{
		Title:     payload.Title,
		Body:      payload.Body,
		TopicName: topic.Name,
		UserID:    uid,
	}
	res := db.Create(&newPost)

	return &newPost, res.Error
}
