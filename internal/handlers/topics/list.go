package topics

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	topics "github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/topics"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"
)

const (
	ListTopics = "topics.HandleList"

	// SuccessfulListTopicsMessage = "Successfully listed topics"
	ErrRetrieveTopics = "Failed to retrieve topics in %s"
)

func NewTopicListResponse(topics []*models.Topic) []render.Renderer {
	list := []render.Renderer{}
	for _, topic := range topics {
		list = append(list, NewTopicResponse(topic))
	}
	return list
}

func HandleList(w http.ResponseWriter, r *http.Request) {
	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, ListTopics))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	topics, err := topics.List(db)
	if err != nil {
		render.Render(w, r, api.ErrRetrieveResource(fmt.Errorf(ErrRetrieveTopics+": %w", ListTopics, err)))
		return
	}
	if err := render.RenderList(w, r, NewTopicListResponse(topics)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}
}
