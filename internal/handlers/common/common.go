package common

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"
)

const (
	ErrRetrieveDatabase = "Failed to retrieve database in %s"
)

func NewPostResponse(post *models.RetrievedPost) *payloads.PostResponse {
	resp := &payloads.PostResponse{RetrievedPost: post}

	return resp
}

func NewPostListResponse(posts []*models.RetrievedPost) []render.Renderer {
	list := []render.Renderer{}
	for _, post := range posts {
		list = append(list, NewPostResponse(post))
	}
	return list
}

func NewCommentResponse(comment *models.RetrievedComment) *payloads.CommentResponse {
	resp := &payloads.CommentResponse{RetrievedComment: comment}

	return resp
}

func NewCommentListResponse(comments []*models.RetrievedComment) []render.Renderer {
	list := []render.Renderer{}
	for _, comment := range comments {
		list = append(list, NewCommentResponse(comment))
	}
	return list
}
