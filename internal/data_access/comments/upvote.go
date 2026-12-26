package comments

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"gorm.io/gorm"
)

func UpvoteComment(db *database.Database, comment *models.RetrievedComment, uid uint) error {

	err := db.Debug().Transaction(func(tx *gorm.DB) error {
		var voteRecord models.CommentVote
		result := tx.Debug().Where("user_id = ? AND comment_id = ?", uid, comment.ID).First(&voteRecord)
		if result.Error == nil {
			// current user already has vote record
			if voteRecord.Upvote {
				// current user already upvoted, do nothing
				return nil
			} else {
				// current user previously downvoted, change to upvote now
				result = tx.Debug().Model(&voteRecord).Update("upvote", true)
				if result.Error != nil {
					return result.Error
				}
				result = tx.Debug().Model(comment.Comment).UpdateColumn("upvotes", gorm.Expr("upvotes + ?", 2)) // from downvote to upvote, change = +2
				if result.Error != nil {
					return result.Error
				}
			}
		} else {
			// current user has not have any vote record yet
			result = tx.Debug().Create(&models.CommentVote{
				UserID:    uid,
				CommentID: comment.ID,
				Upvote:    true,
			})
			if result.Error != nil {
				return result.Error
			}
			result = tx.Debug().Model(comment.Comment).UpdateColumn("upvotes", gorm.Expr("upvotes + ?", 1))
			if result.Error != nil {
				return result.Error
			}
		}

		return nil
	})

	return err
}
