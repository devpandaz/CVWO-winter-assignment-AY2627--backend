package topic_moderators

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func Add(db *database.Database, topic *models.RetrievedTopic, uid uint, payload *payloads.AddModeratorRequest) (*models.TopicModerator, error) {
	permissionRecords := []models.Permission{}
	for permissionName, checked := range payload.CheckboxStates {
		if checked {
			var permissionRecord models.Permission
			res := db.Where("name = ?", permissionName).First(&permissionRecord)
			if res.Error != nil {
				return nil, res.Error
			}
			permissionRecords = append(permissionRecords, permissionRecord)
		}
	}
	newTopicModeratorRecord := models.TopicModerator{
		TopicName:   topic.Name,
		UserID:      uid,
		Permissions: permissionRecords,
	}
	res := db.Create(&newTopicModeratorRecord)

	return &newTopicModeratorRecord, res.Error
}
