package topics

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"gorm.io/gorm"
)

func Create(db *database.Database, topic *models.Topic) (*models.Topic, error) {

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

		result = tx.Create(&models.TopicModerator{
			TopicName:   topic.Name,
			UserID:      2, // TODO: change this after implementing auth, now just placeholder
			Permissions: []models.Permission{everythingPermission},
		})
		if result.Error != nil {
			return result.Error
		}

		return nil // commits transaction
	})

	return topic, err
}
