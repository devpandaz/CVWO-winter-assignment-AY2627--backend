package payloads

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

// ======
// Request and Response payloads for the REST api
// The payloads embed the data model objects.
// ======

// TopicRequest is the request payload for the Topic data model.
type TopicRequest struct {
	*models.Topic
}

func (a *TopicRequest) Bind(r *http.Request) error {
	// a.Topic is nil if no Topic fields are sent in the request. Return an
	// error to avoid a nil pointer dereference.
	if a.Topic == nil {
		return errors.New("missing ALL required Topic fields")
	}
	if a.Topic.Name == "" {
		return errors.New("missing required Topic field: name")
	}
	if a.Topic.DisplayName == "" {
		return errors.New("missing required Topic field: displayName")
	}
	if a.Topic.Description == "" {
		return errors.New("missing required Topic field: description")
	}

	// ATP, all required fields are present

	// now validate Topic.Name
	a.Topic.Name = strings.TrimSpace(a.Topic.Name)
	if l := len(a.Topic.Name); l == 0 || l > 25 {
		return fmt.Errorf("Topic.Name must have 0 < length <= 25, got %v", l)
	}

	if matched, _ := regexp.Match("^[a-zA-Z0-9_]+$", []byte(a.Topic.Name)); !matched {
		return errors.New("Topic.Name: Only letters, numbers and underscore are allowed")
	}

	// now validate Topic.DisplayName
	a.Topic.DisplayName = strings.TrimSpace(a.Topic.DisplayName)
	if l := len(a.Topic.DisplayName); l == 0 || l > 100 {
		return fmt.Errorf("Topic.DisplayName must have 0 < length <= 100, got %v", l)
	}

	// now validate Topic.Description
	a.Topic.Description = strings.TrimSpace(a.Topic.Description)
	if l := len(a.Topic.Description); l == 0 || l > 500 {
		return fmt.Errorf("Topic.Description must have 0 < length <= 500, got %v", l)
	}

	return nil
}

// TopicResponse is the response payload for the Topic data model.
type TopicResponse struct {
	*models.RetrievedTopic
}

func (rd *TopicResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire

	return nil
}

// ToggleFollowTopicResponse is the response payload for /topics/{topicName}/follow
type ToggleFollowTopicResponse struct {
}

func (rd *ToggleFollowTopicResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire
	return nil
}
