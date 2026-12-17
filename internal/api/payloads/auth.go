package payloads

import (
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	// "github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

// ======
// Request and Response payloads for the REST api
// The payloads embed the data model objects.
// ======

// SignUpRequest is the request payload for auth/sign-up
type SignUpRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *SignUpRequest) Bind(r *http.Request) error {

	// now validate username
	a.Username = strings.TrimSpace(a.Username)
	if l := len(a.Username); l < 3 || l > 20 {
		return fmt.Errorf("username must have 3 <= length <= 20, got %v", l)
	}

	if matched, _ := regexp.Match("^[a-zA-Z0-9_-]+$", []byte(a.Username)); !matched {
		return errors.New("Topic.Name: Only letters, numbers, hyphens and underscore are allowed")
	}

	// now validate email
	a.Email = strings.TrimSpace(a.Email)
	_, err := mail.ParseAddress(a.Email)
	if err != nil {
		return errors.New("invalid email")
	}

	// now validate password
	if l := len(a.Password); l < 8 || l > 72 {
		return fmt.Errorf("password must have 8 <= length <= 72, got %v", l)
	}

	return nil
}

// TopicResponse is the response payload for the Topic data model.
// type TopicResponse struct {
// 	*models.Topic
// }

// func (rd *TopicResponse) Render(w http.ResponseWriter, r *http.Request) error {
// 	// Pre-processing before a response is marshalled and sent across the wire
// 	return nil
// }

type SignUpResponse struct {
	StatusText string `json:"status"` // user-level status message
}

func (rd *SignUpResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire
	return nil
}
