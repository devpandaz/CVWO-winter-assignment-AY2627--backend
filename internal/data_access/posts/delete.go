package posts

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func DeletePost(db *database.Database, post *models.RetrievedPost) error {

	res := db.Delete(post.Post)

	return res.Error
}
