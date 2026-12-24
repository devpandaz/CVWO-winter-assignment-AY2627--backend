package topics

import (
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"

	"fmt"
	"log/slog"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/topics"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
)

const (
	EditTopic = "topics.HandleEditTopic"

	ErrEditTopic = "Failed to edit topic in %s"
)

func HandleEditTopic(w http.ResponseWriter, r *http.Request) {
	// requestedTopic set by the TopicCtx middleware
	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)

	if requestedTopic.ModerationsByCurrentUser == nil {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrEditTopic+": user is not moderator", EditTopic)))
		return
	}

	hasConfigPermission := false
	for _, permission := range *requestedTopic.ModerationsByCurrentUser {
		if permission.Name == "Config" || permission.Name == "Everything" {
			hasConfigPermission = true
			break
		}
	}

	if !hasConfigPermission {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrEditTopic+": user does not have 'Config' permission, cannot edit topic look and feel", EditTopic)))
		return
	}

	payload := &payloads.TopicRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(ErrEditTopic, fmt.Errorf("%w", err)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, EditTopic))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	err := topics.Edit(db, payload)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.EmptyResponse{})
}
