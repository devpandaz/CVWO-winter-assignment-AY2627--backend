package topic_moderators

import (
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"

	"fmt"
	"log/slog"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/topic_moderators"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
)

const (
	EditModerator = "moderators.HandleEdit"

	ErrEditModerator = "Failed to edit moderator in %s"
)

func HandleEdit(w http.ResponseWriter, r *http.Request) {
	// requestedTopic set by the TopicCtx middleware
	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)

	if requestedTopic.ModerationsByCurrentUser == nil {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrEditModerator+": user is not moderator", EditModerator)))
		return
	}

	if !(len(requestedTopic.ModerationsByCurrentUser) == 1 && (requestedTopic.ModerationsByCurrentUser)[0].Name == "Everything") {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrEditModerator+": user does not have 'Everything' permission, cannot delete moderator", EditModerator)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, EditModerator))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	payload := &payloads.EditModeratorRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(ErrEditModerator, fmt.Errorf("%w", err)))
		return
	}

	err := topic_moderators.FindOneEverythingModeratorThatIsNotDeletedOrEdited(db, requestedTopic, payload.UID)
	if err != nil {
		slog.Error(fmt.Sprintf(ErrEditModerator+": only 1 `Everything` moderator left (self), cannot edit self as self must stay as 'Everything' moderator", EditModerator))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	err = topic_moderators.Edit(db, requestedTopic, payload)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.EmptyResponse{})
}
