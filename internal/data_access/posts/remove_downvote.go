package posts

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"gorm.io/gorm"
)

func RemoveDownvoteOfPost(db *database.Database, post *models.RetrievedPost, uid uint) error {

	err := db.Transaction(func(tx *gorm.DB) error {
		res := tx.Where("post_id = ? AND user_id = ?", post.ID, uid).Delete(&models.PostVote{})
		if res.Error != nil {
			return res.Error
		}

		tx.Model(post.Post).UpdateColumn("upvotes", gorm.Expr("upvotes + ?", +1))

		return nil
	})

	return err
}
