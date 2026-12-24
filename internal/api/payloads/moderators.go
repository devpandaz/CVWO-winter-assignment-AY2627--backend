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

type EditModeratorRequest struct {
	UID            uint            `json:"uid"`
	CheckboxStates map[string]bool `json:"checkboxStates"`
}

func (a *EditModeratorRequest) Bind(r *http.Request) error {
	hasAtLeastOnePermission := false
	for _, checked := range a.CheckboxStates {
		if checked {
			hasAtLeastOnePermission = true
			break
		}
	}
	if !hasAtLeastOnePermission {
		return fmt.Errorf("Must specify at least one permission")
	}

	for permissionName, checked := range a.CheckboxStates {
		if checked && permissionName == "Everything" {
			// only need to save "Everything" to db, set everything else to false so they wont be saved to db
			for permissionName := range a.CheckboxStates {
				if permissionName != "Everything" {
					a.CheckboxStates[permissionName] = false
				}
			}
			break
		}
	}

	return nil
}

type AddModeratorRequest struct {
	Username       string          `json:"username"`
	CheckboxStates map[string]bool `json:"checkboxStates"`
}

func (a *AddModeratorRequest) Bind(r *http.Request) error {
	hasAtLeastOnePermission := false
	for _, checked := range a.CheckboxStates {
		if checked {
			hasAtLeastOnePermission = true
			break
		}
	}
	if !hasAtLeastOnePermission {
		return fmt.Errorf("Must specify at least one permission")
	}

	for permissionName, checked := range a.CheckboxStates {
		if checked && permissionName == "Everything" {
			// only need to save "Everything" to db, set everything else to false so they wont be saved to db
			for permissionName := range a.CheckboxStates {
				if permissionName != "Everything" {
					a.CheckboxStates[permissionName] = false
				}
			}
			break
		}
	}

	return nil
}

type AddModeratorResponse struct {
	Username    string              `json:"username"`
	Permissions []models.Permission `json:"permissions"`
}

func (rd *AddModeratorResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire
	return nil
}
