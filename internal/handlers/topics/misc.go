package topics

import (
	apiTopics "github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/topics"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

const (
	ErrRetrieveDatabase = "Failed to retrieve database in %s"

	ErrInvalidRequest = "Invalid request in %s"
)

func NewTopicResponse(topic *models.Topic) *apiTopics.TopicResponse {
	resp := &apiTopics.TopicResponse{Topic: topic}

	return resp
}
