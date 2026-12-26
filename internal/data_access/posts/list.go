package posts

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func List(db *database.Database, topic *models.RetrievedTopic, currentUserID uint) ([]*models.RetrievedPost, error) {

	// we list posts that are not "[deleted]", but actually the "[deleted]" post is still reachable via permalink

	var posts []models.Post
	res := db.Where("topic_name = ? AND user_id IS NOT NULL", topic.Name).Preload("User").Find(&posts)
	if res.Error != nil {
		return nil, res.Error
	}

	mposts := make([]*models.RetrievedPost, len(posts))
	for i, post := range posts {
		var voteRecord models.PostVote
		result := db.Where("user_id = ? AND post_id = ?", currentUserID, post.ID).First(&voteRecord)

		hasVoteRecord := result.Error == nil
		if hasVoteRecord {
			mposts[i] = &models.RetrievedPost{Post: &post, UpvotedByCurrentUser: &voteRecord.Upvote}
		} else {

			mposts[i] = &models.RetrievedPost{Post: &post, UpvotedByCurrentUser: nil}
		}
	}
	return mposts, nil
}
