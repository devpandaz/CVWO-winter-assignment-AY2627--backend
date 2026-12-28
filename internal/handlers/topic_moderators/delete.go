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
	DeleteModerator = "moderators.HandleDelete"

	ErrDeleteModerator = "Failed to delete moderator in %s"
)

func HandleDelete(w http.ResponseWriter, r *http.Request) {
	// requestedTopic set by the TopicCtx middleware
	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)

	if requestedTopic.ModerationsByCurrentUser == nil {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrDeleteModerator+": user is not moderator", DeleteModerator)))
		return
	}

	if !(len(requestedTopic.ModerationsByCurrentUser) == 1 && (requestedTopic.ModerationsByCurrentUser)[0].Name == "Everything") {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrDeleteModerator+": user does not have 'Everything' permission, cannot delete moderator", DeleteModerator)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, DeleteModerator))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	payload := &payloads.DeleteModeratorRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(ErrDeleteModerator, fmt.Errorf("%w", err)))
		return
	}

	err := topic_moderators.FindOneEverythingModeratorThatIsNotDeletedOrEdited(db, requestedTopic, payload.UID)
	if err != nil {
		slog.Error(fmt.Sprintf(ErrDeleteModerator+": only 1 `Everything` moderator left (self), cannot delete self as moderator as this would leave the Topic modless", DeleteModerator))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	err = topic_moderators.Delete(db, requestedTopic, payload.UID)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.EmptyResponse{})
}
