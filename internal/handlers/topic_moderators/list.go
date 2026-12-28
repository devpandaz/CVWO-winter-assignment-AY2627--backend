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
	GetModerators = "moderators.HandleGet"

	ErrRetrieveModerators = "Failed to retrieve moderators in %s"
)

func NewTopicModeratorListResponse(topicModerators []models.TopicModerator) []render.Renderer {
	list := []render.Renderer{}
	for _, topicModerator := range topicModerators {
		list = append(list, NewTopicModeratorResponse(topicModerator))
	}
	return list
}
func NewTopicModeratorResponse(topicModerator models.TopicModerator) *payloads.ModeratorResponse {
	resp := &payloads.ModeratorResponse{TopicModerator: topicModerator}

	return resp
}

func HandleList(w http.ResponseWriter, r *http.Request) {

	// requestedTopic set by the TopicCtx middleware
	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)

	if requestedTopic.ModerationsByCurrentUser == nil {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRetrieveModerators+": user is not moderator", GetModerators)))
		return
	}

	if !(len(requestedTopic.ModerationsByCurrentUser) == 1 && (requestedTopic.ModerationsByCurrentUser)[0].Name == "Everything") {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRetrieveModerators+": user does not have 'Everything' permission, cannot have access to moderators", GetModerators)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, GetModerators))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	moderators, err := topic_moderators.ListByTopic(db, requestedTopic)
	if err != nil {
		slog.Error(fmt.Sprintf(ErrRetrieveModerators+"%s", GetModerators, err.Error()))
		render.Render(w, r, api.ErrRetrieveResource)
		return
	}
	if err := render.RenderList(w, r, NewTopicModeratorListResponse(moderators)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}

}
