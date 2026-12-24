package payloads

import (
	"net/http"
)

// ======
// Request and Response payloads for the REST api
// The payloads embed the data model objects.
// ======

// ModeratorResponse is the response payload for the RetrievedTopicModerator data model.
type EmptyResponse struct {
}

func (rd *EmptyResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire

	return nil
}
