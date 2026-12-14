package topics

import (
	"fmt"
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	topics "github.com/devpandaz/CVWO-winter-assignment-2027/internal/dataaccess/topics"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"
)

const (
	ListTopics = "topics.HandleList"

	SuccessfulListTopicsMessage = "Successfully listed topics"
	ErrRetrieveDatabase         = "Failed to retrieve database in %s"
	ErrRetrieveTopics           = "Failed to retrieve topics in %s"
	ErrEncodeView               = "Failed to encode view in %s"
)

// TopicResponse is the response payload for the TopicResponse data model.
type TopicResponse struct {
	*models.Topic
}

func NewTopicResponse(topic *models.Topic) *TopicResponse {
	resp := &TopicResponse{topic}

	return resp
}
func (rd *TopicResponse) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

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
		render.Render(w, r, api.ErrRetrieveDatabase(fmt.Errorf(ErrRetrieveDatabase, ListTopics)))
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
