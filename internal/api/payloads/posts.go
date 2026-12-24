package payloads

import (
	"fmt"
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

// ======
// Request and Response payloads for the REST api
// The payloads embed the data model objects.
// ======

type CreatePostRequest struct {
	Title string `gorm:"title"`
	Body  string `gorm:"body"`
}

func (a *CreatePostRequest) Bind(r *http.Request) error {
	if a.Title == "" {
		return fmt.Errorf("Post title is required")
	}

	return nil
}

type CreatePostResponse struct {
	*models.Post
}

func (rd *CreatePostResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire
	return nil
}
