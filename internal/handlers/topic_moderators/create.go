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
	CreateModerator = "moderators.HandleCreate"

	ErrCreateModerator = "Failed to create moderator in %s"
)

func HandleCreate(w http.ResponseWriter, r *http.Request) {
	// requestedTopic set by the TopicCtx middleware
	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)

	if requestedTopic.ModerationsByCurrentUser == nil {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrCreateModerator+": user is not moderator", CreateModerator)))
		return
	}

	if !(len(requestedTopic.ModerationsByCurrentUser) == 1 && (requestedTopic.ModerationsByCurrentUser)[0].Name == "Everything") {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrCreateModerator+": user does not have 'Everything' permission, cannot add moderator", CreateModerator)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, CreateModerator))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	payload := &payloads.AddModeratorRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(ErrCreateModerator, fmt.Errorf("%w", err)))
		return
	}

	// check username exists
	userToBeAddedAsModerator, err := topic_moderators.CheckUsernameExistsAndNotModeratorYet(db, requestedTopic.Name, payload.Username)
	if err != nil {
		render.Render(w, r, api.ErrInvalidRequest(ErrCreateModerator, fmt.Errorf("%w", err)))
		return
	}

	newTopicModeratorRecord, err := topic_moderators.Add(db, requestedTopic, userToBeAddedAsModerator.ID, payload)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusCreated)
	render.Render(w, r, &payloads.AddModeratorResponse{Username: userToBeAddedAsModerator.Name, Permissions: newTopicModeratorRecord.Permissions})
}
