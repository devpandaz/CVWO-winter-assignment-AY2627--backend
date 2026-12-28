package topic_moderators

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func ListByTopic(db *database.Database, topic *models.RetrievedTopic) ([]models.TopicModerator, error) {

	var topicModerators []models.TopicModerator
	res := db.Where("topic_name = ?", topic.Name).Preload("User").Preload("Permissions").Find(&topicModerators)
	if res.Error != nil {
		return nil, res.Error
	}

	return topicModerators, nil
}

func ListModeratingTopicsByCurrentUser(db *database.Database, currentUser *models.User) ([]models.TopicModerator, error) {

	var topicModerators []models.TopicModerator
	res := db.Where("user_id = ?", currentUser.ID).Preload("Topic").Preload("Permissions").Find(&topicModerators)
	if res.Error != nil {
		return nil, res.Error
	}

	return topicModerators, nil
}
