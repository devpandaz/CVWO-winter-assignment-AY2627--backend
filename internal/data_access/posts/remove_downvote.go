package posts

import (
	"fmt"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func RemoveDownvoteOfPost(db *database.Database, post *models.RetrievedPost, uid uint) error {

	err := db.Transaction(func(tx *gorm.DB) error {
		var deletedPostVoteRecords []models.PostVote
		res := tx.Clauses(clause.Returning{}).Where("post_id = ? AND user_id = ?", post.ID, uid).Delete(&deletedPostVoteRecords)
		if res.Error != nil {
			return res.Error
		}
		if len(deletedPostVoteRecords) == 0 {
			return fmt.Errorf("no downvote record found, cannot remove downvote")
		}

		res = tx.Model(post.Post).UpdateColumn("upvotes", gorm.Expr("upvotes + ?", +1))
		if res.Error != nil {
			return res.Error
		}

		return nil
	})

	return err
}
