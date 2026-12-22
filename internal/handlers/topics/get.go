package topics

import (
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"
)

const (
	GetTopic = "topics.HandleGet"

	ErrRetrieveTopic = "Failed to retrieve topic in %s"
)

func HandleGet(w http.ResponseWriter, r *http.Request) {

	// requestedTopic set by the TopicCtx middleware
	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)

	if err := render.Render(w, r, NewTopicResponse(requestedTopic)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}
}
