package topics

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func NewTopicResponse(topic *models.RetrievedTopic) *payloads.TopicResponse {
	resp := &payloads.TopicResponse{RetrievedTopic: topic}

	return resp
}
