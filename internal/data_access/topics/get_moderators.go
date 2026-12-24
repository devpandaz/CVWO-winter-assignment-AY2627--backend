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

func FindOneEverythingModeratorThatIsNotDeletedOrEdited(db *database.Database, topic *models.RetrievedTopic, deletedModeratorUID uint) error {
	var record models.TopicModerator_Permission

	res := db.Where("topic_moderator_topic_name = ? AND permission_id = ? AND topic_moderator_user_id <> ?", topic.Name, 1, deletedModeratorUID).First(&record)
	return res.Error
}
