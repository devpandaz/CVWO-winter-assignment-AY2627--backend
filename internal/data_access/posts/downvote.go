package posts

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"gorm.io/gorm"
)

func DownvotePost(db *database.Database, post *models.RetrievedPost, uid uint) error {

	err := db.Transaction(func(tx *gorm.DB) error {

		var voteRecord models.PostVote
		result := tx.Where("user_id = ? AND post_id = ?", uid, post.ID).First(&voteRecord)
		if result.Error == nil {
			// current user already has vote record
			if !voteRecord.Upvote {
				// current user already DOWNvoted, do nothing
				return nil
			} else {
				// current user previously UPvoted, change to DOWNvote now
				result = tx.Model(&voteRecord).Update("upvote", false)
				if result.Error != nil {
					return result.Error
				}
				result = tx.Model(post.Post).UpdateColumn("upvotes", gorm.Expr("upvotes + ?", -2)) // from UPvote to DOWNvote, change = -2
				if result.Error != nil {
					return result.Error
				}
			}
		} else {
			// current user has not have any vote record yet
			result = tx.Create(&models.PostVote{
				UserID: uid,
				PostID: post.ID,
				Upvote: false, // DOWN
			})
			if result.Error != nil {
				return result.Error
			}
			result = tx.Model(post.Post).UpdateColumn("upvotes", gorm.Expr("upvotes + ?", -1))
			if result.Error != nil {
				return result.Error
			}
		}

		return nil
	})

	return err
}
