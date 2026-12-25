package payloads

import (
	"net/http"
)

// ======
// Request and Response payloads for the REST api
// The payloads embed the data model objects.
// ======

type EmptyRequest struct {
}

func (a *EmptyRequest) Bind(r *http.Request) error {
	return nil
}

type EmptyResponse struct {
}

func (rd *EmptyResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire

	return nil
}
