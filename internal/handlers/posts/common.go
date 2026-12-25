package posts

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func NewPostResponse(post *models.RetrievedPost) *payloads.PostResponse {
	resp := &payloads.PostResponse{RetrievedPost: post}

	return resp
}
