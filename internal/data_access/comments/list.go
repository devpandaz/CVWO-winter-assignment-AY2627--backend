package comments

import (
	"fmt"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/topics"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func ListByPost(db *database.Database, post *models.RetrievedPost, currentUserID uint) (int, []*models.RetrievedComment, error) {
	var comments []models.Comment
	res := db.Debug().Where("post_id = ?", post.ID).Preload("User").Order("created_at").Find(&comments)
	if res.Error != nil {
		return 0, nil, res.Error
	}

	mcomments := indicateIfEachCommentIsUpvotedByCurrentUser(db, comments, currentUserID)

	// group replies of comment recursively
	// (a reply is also a comment, just nested)
	visited := make([]bool, len(comments))
	for i := 0; i < len(mcomments); i++ {
		visited[i] = false
	}
	mmcomments := f(mcomments, visited, "")
	// ===

	return len(comments), mmcomments, nil
}

// group replies of comment recursively
// (a reply is also a comment, just nested)
func f(allComments []*models.RetrievedComment, visited []bool, parentPath string) []*models.RetrievedComment {
	comments := []*models.RetrievedComment{}

	for i, c := range allComments {
		if (visited)[i] {
			continue
		}
		if c.Path != parentPath {
			continue
		}
		(visited)[i] = true
		if c.Path == "" {
			c.Replies = f(allComments, visited, parentPath+fmt.Sprintf("%d", c.ID))
		} else {
			c.Replies = f(allComments, visited, parentPath+fmt.Sprintf(".%d", c.ID))
		}
		comments = append(comments, c)
	}

	return comments
}

func ListByUser(db *database.Database, requestedUser *models.User, currentUserID uint) ([]*models.RetrievedComment, error) {
	var comments []models.Comment
	res := db.Debug().Where("user_id = ?", requestedUser.ID).Preload("Post").Order("created_at desc").Find(&comments)
	if res.Error != nil {
		return nil, res.Error
	}

	mcomments := indicateIfEachCommentIsUpvotedByCurrentUser(db, comments, currentUserID)

	for i, mcomment := range mcomments {
		// ===
		topicOfThisPost, err := topics.GetByName(db, mcomment.Post.TopicName, currentUserID)
		if err != nil {
			return nil, err
		}
		mcomments[i].Topic = topicOfThisPost
		// ===

		mcomments[i].User = *requestedUser

	}

	return mcomments, nil
}

func indicateIfEachCommentIsUpvotedByCurrentUser(db *database.Database, comments []models.Comment, currentUserID uint) []*models.RetrievedComment {
	// == set UpvotedByCurrentUser for every comment
	mcomments := make([]*models.RetrievedComment, len(comments))
	for i, comment := range comments {
		var voteRecord models.CommentVote
		result := db.Where("user_id = ? AND comment_id = ?", currentUserID, comment.ID).First(&voteRecord)

		hasVoteRecord := result.Error == nil
		if hasVoteRecord {
			mcomments[i] = &models.RetrievedComment{Comment: &comment, UpvotedByCurrentUser: &voteRecord.Upvote}
		} else {
			mcomments[i] = &models.RetrievedComment{Comment: &comment, UpvotedByCurrentUser: nil}
		}
	}
	// ==

	return mcomments
}
