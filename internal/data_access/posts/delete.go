package posts

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func DeletePost(db *database.Database, post *models.RetrievedPost) error {

	// Like in Reddit, deleting a post blanks out the author's username and post content
	// res := db.Delete(post.Post)
	res := db.Debug().Exec("UPDATE posts SET user_id = NULL, body = NULL WHERE id = ?", post.ID)

	return res.Error
}
