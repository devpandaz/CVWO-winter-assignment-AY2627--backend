package topic_moderators

import (
	"strings"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func GetUserModeratingRecord(db *database.Database, topicName string, uid uint) (*models.TopicModerator, error) {
	var moderatingRecord models.TopicModerator
	res := db.Where("LOWER(topic_name) = ? AND user_id = ?", strings.ToLower(topicName), uid).Preload("Permissions").First(&moderatingRecord)
	return &moderatingRecord, res.Error
}

func FindOneEverythingModeratorThatIsNotDeletedOrEdited(db *database.Database, topic *models.RetrievedTopic, deletedModeratorUID uint) error {
	var record models.TopicModerator_Permission

	res := db.Where("topic_moderator_topic_name = ? AND permission_id = ? AND topic_moderator_user_id <> ?", topic.Name, 1, deletedModeratorUID).First(&record)
	return res.Error
}
