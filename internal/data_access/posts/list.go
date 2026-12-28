package posts

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/topics"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func ListByTopic(db *database.Database, topic *models.RetrievedTopic, currentUserID uint) ([]*models.RetrievedPost, error) {

	// user_id IS NULL means post is "[deleted]"
	// we list posts that are not "[deleted]", but actually the "[deleted]" post is still reachable via permalink

	var posts []models.Post
	res := db.Where("topic_name = ? AND user_id IS NOT NULL", topic.Name).Order("created_at desc").Preload("User").Find(&posts)
	if res.Error != nil {
		return nil, res.Error
	}

	mposts := indicateIfEachPostIsUpvotedByCurrentUser(db, posts, currentUserID)

	return mposts, nil
}

func ListCreatedByUser(db *database.Database, requestedUser *models.User, currentUserID uint) ([]*models.RetrievedPost, error) {
	// user_id IS NULL means post is "[deleted]"
	// we list posts that are not "[deleted]", but actually the "[deleted]" post is still reachable via permalink

	var posts []models.Post
	res := db.Where("user_id = ?", requestedUser.ID).Order("created_at desc").Find(&posts)
	if res.Error != nil {
		return nil, res.Error
	}

	mposts := indicateIfEachPostIsUpvotedByCurrentUser(db, posts, currentUserID)

	for i, mpost := range mposts {
		// ===
		topicOfThisPost, err := topics.GetByName(db, mpost.TopicName, currentUserID)
		if err != nil {
			return nil, err
		}
		mposts[i].Topic = topicOfThisPost
		// ===

		mposts[i].User = *requestedUser

	}

	return mposts, nil
}

func indicateIfEachPostIsUpvotedByCurrentUser(db *database.Database, posts []models.Post, currentUserID uint) []*models.RetrievedPost {
	// indicate if each post is upvoted by current user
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
	return mposts
}

func ListVotedByCurrentUser(db *database.Database, currentUser *models.User, upvote bool) ([]*models.RetrievedPost, error) {
	// user_id IS NULL means post is "[deleted]"
	// we list posts that are not "[deleted]", but actually the "[deleted]" post is still reachable via permalink

	var posts []models.Post
	res := db.Joins("JOIN post_votes ON posts.id = post_votes.post_id").Where("posts.user_id IS NOT NULL AND post_votes.upvote = ? AND post_votes.user_id = ?", upvote, currentUser.ID).Order("post_votes.updated_at desc").Preload("User").Find(&posts)
	if res.Error != nil {
		return nil, res.Error
	}

	mposts := indicateIfEachPostIsUpvotedByCurrentUser(db, posts, currentUser.ID)

	for i, mpost := range mposts {
		// ===
		topicOfThisPost, err := topics.GetByName(db, mpost.TopicName, currentUser.ID)
		if err != nil {
			return nil, err
		}
		mposts[i].Topic = topicOfThisPost
		// ===
	}

	return mposts, nil
}
