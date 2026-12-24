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
	GetModerators = "topics.HandleGetModerators"

	ErrRetrieveModerators = "Failed to retrieve moderators in %s"
)

func NewModeratorListResponse(topicModerators []*models.RetrievedTopicModerator) []render.Renderer {
	list := []render.Renderer{}
	for _, topicModerator := range topicModerators {
		list = append(list, NewModeratorResponse(topicModerator))
	}
	return list
}
func NewModeratorResponse(topicModerator *models.RetrievedTopicModerator) *payloads.ModeratorResponse {
	resp := &payloads.ModeratorResponse{RetrievedTopicModerator: *topicModerator}

	return resp
}

func HandleGetModerators(w http.ResponseWriter, r *http.Request) {

	// requestedTopic set by the TopicCtx middleware
	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)

	if requestedTopic.ModerationsByCurrentUser == nil {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRetrieveModerators+": user is not moderator", GetModerators)))
		return
	}

	if !(len(*requestedTopic.ModerationsByCurrentUser) == 1 && (*requestedTopic.ModerationsByCurrentUser)[0].Name == "Everything") {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRetrieveModerators+": user does not have 'Everything' permission, cannot have access to moderators", GetModerators)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, GetModerators))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	moderators, err := topics.GetModerators(db, requestedTopic)
	if err != nil {
		slog.Error(fmt.Sprintf(ErrRetrieveModerators+"%s", GetModerators, err.Error()))
		render.Render(w, r, api.ErrRetrieveResource)
		return
	}
	if err := render.RenderList(w, r, NewModeratorListResponse(moderators)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}

}
