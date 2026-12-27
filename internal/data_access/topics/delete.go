package topics

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func Delete(db *database.Database, topic *models.RetrievedTopic) error {
	res := db.Delete(topic.Topic)
	return res.Error
}
