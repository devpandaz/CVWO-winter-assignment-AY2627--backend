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
	DeleteTopic = "topics.HandleDeleteTopic"

	ErrDeleteTopic = "Failed to delete topic in %s"
)

func HandleDelete(w http.ResponseWriter, r *http.Request) {
	// requestedTopic set by the TopicCtx middleware
	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)

	if requestedTopic.ModerationsByCurrentUser == nil {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrDeleteTopic+": user is not moderator", DeleteTopic)))
		return
	}

	if !(len(requestedTopic.ModerationsByCurrentUser) == 1 && (requestedTopic.ModerationsByCurrentUser)[0].Name == "Everything") {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrDeleteTopic+": user does not have 'Everything' permission, cannot delete moderator", DeleteTopic)))
		return
	}

	payload := &payloads.EmptyRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(ErrDeleteTopic, fmt.Errorf("%w", err)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, DeleteTopic))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	err := topics.Delete(db, requestedTopic)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.EmptyResponse{})
}
