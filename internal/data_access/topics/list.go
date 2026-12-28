package topics

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

// type RetrievedTopicWithoutModerationsByCurrentUser struct {
// 	*models.Topic
// 	FollowedByCurrentUser bool `json:"followedByCurrentUser"`
// }

func List(db *database.Database, currentUserID uint) ([]models.RetrievedTopic, error) {

	// var topics []*RetrievedTopicWithoutModerationsByCurrentUser
	// res := db.Raw(`
	// 	SELECT
	// 	"topics"."name",
	// 	"topics"."display_name",
	// 	"topics"."description",
	// 	"topics"."created_at",
	// 	"topics"."updated_at",
	// 	CASE "topic_followers"."user_id" WHEN ? THEN true ELSE false END as "followed_by_current_user"
	// 	FROM
	// 	"topics"
	// 	LEFT JOIN topic__banned_users ON topic__banned_users.topic_name = topics.name
	// 	AND topic__banned_users.user_id = ?
	// 	LEFT JOIN topic_followers on topic_followers.topic_name = topics.name
	// 	AND topic_followers.user_id = ?
	// 	WHERE
	// 	topic__banned_users.user_id IS NULL;

	// `, currentUserID, currentUserID, currentUserID).Scan(&topics)

	var topics []models.Topic
	res := db.Find(&topics)
	if res.Error != nil {
		return nil, res.Error
	}

	mtopics := make([]models.RetrievedTopic, len((topics)))
	for i, t := range topics {
		var moderationsByCurrentUser []models.Permission
		userModeratingRecord, err := GetUserModeratingRecord(db, t.Name, currentUserID)
		if err == nil {
			// current user is moderator of this topic
			moderationsByCurrentUser = userModeratingRecord.Permissions
		}
		// mtopics[i] = models.RetrievedTopic{Topic: t.Topic, FollowedByCurrentUser: t.FollowedByCurrentUser, ModerationsByCurrentUser: moderationsByCurrentUser}
		mtopics[i] = models.RetrievedTopic{Topic: &t, ModerationsByCurrentUser: moderationsByCurrentUser}
	}

	return mtopics, res.Error
}
