package payloads

import (
	// "errors"
	// "fmt"
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

// ======
// Request and Response payloads for the REST api
// The payloads embed the data model objects.
// ======

type CommentRequest struct {
	*models.Comment
}

func (a *CommentRequest) Bind(r *http.Request) error {
	// if a.Post == nil {
	// 	return errors.New("missing ALL required Post fields")
	// }
	// if a.Title == "" {
	// 	return fmt.Errorf("Post title is required")
	// }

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
