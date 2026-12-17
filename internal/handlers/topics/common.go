package topics

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func NewTopicResponse(topic *models.Topic) *payloads.TopicResponse {
	resp := &payloads.TopicResponse{Topic: topic}

	return resp
}
