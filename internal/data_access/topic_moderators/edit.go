package topic_moderators

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func Edit(db *database.Database, topic *models.RetrievedTopic, payload *payloads.EditModeratorRequest) error {

	var topicModeratorRecord models.TopicModerator
	res := db.Where("topic_name = ? AND user_id = ?", topic.Name, payload.UID).First(&topicModeratorRecord)
	if res.Error != nil {
		return res.Error
	}

	newPermissions := []*models.Permission{}
	for permissionName, checked := range payload.CheckboxStates {
		if checked {
			var permissionRecord models.Permission
			res := db.Where("name = ?", permissionName).First(&permissionRecord)
			if res.Error != nil {
				return res.Error
			}
			newPermissions = append(newPermissions, &permissionRecord)
		}
	}

	db.Model(&topicModeratorRecord).Association("Permissions").Replace(newPermissions)

	return res.Error
}
