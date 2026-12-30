package topics

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"gorm.io/gorm"
)

type TopicNameAlreadyExistErr string

func Create(db *database.Database, topic *models.Topic, creatorUID uint) (*models.Topic, error) {

	err := db.Transaction(func(tx *gorm.DB) error {
		result := tx.Create(topic)
		if result.Error != nil {
			return result.Error
		}

		var everythingPermission models.Permission
		result = db.First(&everythingPermission, "name = ?", "Everything")
		if result.Error != nil {
			return result.Error
		}

		// the user who created this topic is the first moderator with "Everything" permission
		result = tx.Create(&models.TopicModerator{
			TopicName:   topic.Name,
			UserID:      creatorUID,
			Permissions: []models.Permission{everythingPermission},
		})
		if result.Error != nil {
			return result.Error
		}

		return nil // commits transaction
	})

	return topic, err
}
