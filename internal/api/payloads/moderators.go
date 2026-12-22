package payloads

import (
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

// ======
// Request and Response payloads for the REST api
// The payloads embed the data model objects.
// ======

// ModeratorResponse is the response payload for the RetrievedTopicModerator data model.
type ModeratorResponse struct {
	models.RetrievedTopicModerator
}

func (rd *ModeratorResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire

	return nil
}

type DeleteModeratorRequest struct {
	UID uint `json:"uid"`
}

func (a *DeleteModeratorRequest) Bind(r *http.Request) error {
	return nil
}

type DeleteModeratorResponse struct {
}

func (rd *DeleteModeratorResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire
	return nil
}
