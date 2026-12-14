package topics

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func List(db *database.Database) ([]*models.Topic, error) {

	var topics []*models.Topic
	res := db.Find(&topics)

	return topics, res.Error
}
