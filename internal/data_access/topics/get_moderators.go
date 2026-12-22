package topics

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func GetModerators(db *database.Database, topic *models.RetrievedTopic) ([]*models.RetrievedTopicModerator, error) {

	var topicModerators []models.TopicModerator
	res := db.Where("topic_name = ?", topic.Name).Preload("Permissions").Find(&topicModerators)
	if res.Error != nil {
		return nil, res.Error
	}

	retrievedTopicModerators := make([]*models.RetrievedTopicModerator, len(topicModerators))
	for i, tm := range topicModerators {
		var user models.User
		res := db.Find(&user, tm.UserID)
		if res.Error != nil {
			return nil, res.Error
		}

		retrievedTopicModerators[i] = &models.RetrievedTopicModerator{User: user, Permissions: tm.Permissions}
	}

	return retrievedTopicModerators, nil
}

func GetModeratorsCount(db *database.Database, topic *models.RetrievedTopic) (int64, error) {
	var count int64

	// Counting users with specific names
	res := db.Model(&models.TopicModerator{}).Where("topic_name = ?", topic.Name).Count(&count)
	return count, res.Error
}
