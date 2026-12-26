package comments

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func EditComment(db *database.Database, comment *models.RetrievedComment, payload *payloads.CommentRequest) error {

	res := db.Model(comment.Comment).Updates(map[string]any{"body": payload.Body})

	return res.Error
}
