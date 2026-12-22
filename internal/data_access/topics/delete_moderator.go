package topics

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func DeleteModerator(db *database.Database, topic *models.RetrievedTopic, uid uint) error {

	res := db.Debug().Delete(&models.TopicModerator{}, "topic_name = ? AND user_id = ?", topic.Name, uid) // unfollow

	return res.Error
}
