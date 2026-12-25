package posts

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func Get(db *database.Database, postID string, currentUserID uint) (*models.RetrievedPost, error) {

	var requestedPost models.Post
	res := db.Preload("User").First(&requestedPost, postID)
	requestedPost.User.Password = "" // hide the password hash
	if res.Error != nil {
		return nil, res.Error
	}

	var voteRecord models.PostVote
	result := db.Where("user_id = ? AND post_id = ?", currentUserID, postID).First(&voteRecord)

	hasVoteRecord := result.Error == nil
	if hasVoteRecord {
		return &models.RetrievedPost{Post: &requestedPost, UpvotedByCurrentUser: &voteRecord.Upvote}, nil
	} else {

		return &models.RetrievedPost{Post: &requestedPost, UpvotedByCurrentUser: nil}, nil
	}

}
