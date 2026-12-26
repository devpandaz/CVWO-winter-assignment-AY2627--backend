package comments

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func Get(db *database.Database, commentID string, currentUserID uint) (*models.RetrievedComment, error) {

	var requestedComment models.Comment
	res := db.Preload("User").First(&requestedComment, commentID)
	if res.Error != nil {
		return nil, res.Error
	}

	var voteRecord models.CommentVote
	result := db.Where("user_id = ? AND comment_id = ?", currentUserID, commentID).First(&voteRecord)

	hasVoteRecord := result.Error == nil
	if hasVoteRecord {
		return &models.RetrievedComment{Comment: &requestedComment, UpvotedByCurrentUser: &voteRecord.Upvote}, nil
	} else {

		return &models.RetrievedComment{Comment: &requestedComment, UpvotedByCurrentUser: nil}, nil
	}

}
