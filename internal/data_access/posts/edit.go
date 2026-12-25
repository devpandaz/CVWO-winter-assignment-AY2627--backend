package posts

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func EditPost(db *database.Database, topic *models.RetrievedTopic, post *models.RetrievedPost, payload *payloads.PostRequest) error {

	res := db.Model(post.Post).Updates(map[string]any{"title": payload.Title, "body": payload.Body})

	return res.Error
}
