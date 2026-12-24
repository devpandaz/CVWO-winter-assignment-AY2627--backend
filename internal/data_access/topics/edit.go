package topics

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func Edit(db *database.Database, payload *payloads.TopicRequest) error {
	// Update attributes with `map`
	res := db.Model(&models.Topic{}).Where("name = ?", payload.Name).Updates(map[string]any{"display_name": payload.DisplayName, "description": payload.Description})
	return res.Error
}
