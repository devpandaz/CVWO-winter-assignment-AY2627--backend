package comments

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func CreateComment(db *database.Database, post *models.RetrievedPost, currentUserID uint, payload *payloads.CommentRequest) (*models.Comment, error) {
	newComment := models.Comment{
		Body:   payload.Body,
		Path:   payload.Path,
		PostID: post.ID,
		UserID: &currentUserID,
	}
	res := db.Create(&newComment)

	return &newComment, res.Error
}
