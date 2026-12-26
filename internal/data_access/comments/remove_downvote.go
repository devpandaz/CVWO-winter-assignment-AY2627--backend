package comments

import (
	"fmt"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func RemoveDownvoteOfComment(db *database.Database, comment *models.RetrievedComment, uid uint) error {

	err := db.Transaction(func(tx *gorm.DB) error {

		var deletedCommentVoteRecords []models.CommentVote
		res := tx.Clauses(clause.Returning{}).Where("comment_id = ? AND user_id = ?", comment.ID, uid).Delete(&deletedCommentVoteRecords)
		if res.Error != nil {
			return res.Error
		}
		if len(deletedCommentVoteRecords) == 0 {
			return fmt.Errorf("no downvote record found, cannot remove downvote")
		}

		res = tx.Model(comment.Comment).UpdateColumn("upvotes", gorm.Expr("upvotes + ?", +1))
		if res.Error != nil {
			return res.Error
		}

		return nil
	})

	return err
}
