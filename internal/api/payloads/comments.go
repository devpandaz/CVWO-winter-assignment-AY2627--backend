package payloads

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"
)

// ======
// Request and Response payloads for the REST api
// The payloads embed the data model objects.
// ======

type CommentRequest struct {
	*models.Comment
}

func (a *CommentRequest) Bind(r *http.Request) error {
	if a.Comment == nil {
		return errors.New("missing ALL required Comment fields")
	}
	if a.Body == "<p></p>" || a.Body == "" {
		return fmt.Errorf("Comment body is required")
	}

	return nil
}

type CommentResponse struct {
	*models.RetrievedComment
}

func (rd *CommentResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire
	rd.User.Password = "" // hide user password hash
	rd.User.Email = ""    // hide user email
	return nil
}

type ListCommentsResponse struct {
	Count    int               `json:"count"`
	Comments []render.Renderer `json:"comments"`
}

func (rd *ListCommentsResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire
	return nil
}
