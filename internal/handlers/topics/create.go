package topics

import (
	"fmt"
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	topics "github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/topics"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/go-chi/render"
)

const (
	CreateTopic = "topics.HandleCreate"

	// SuccessfulListTopicsMessage = "Successfully listed topics"

	ErrCreateTopic = "Failed to create topic in %s"
)

func HandleCreate(w http.ResponseWriter, r *http.Request) {
	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		render.Render(w, r, api.ErrRetrieveDatabase(fmt.Errorf(common.ErrRetrieveDatabase, CreateTopic)))
		return
	}

	payload := &payloads.TopicRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(fmt.Errorf(common.ErrInvalidRequest+": %w", CreateTopic, err)))
		return
	}

	topic, err := topics.Create(db, payload.Topic)
	if err != nil {
		render.Render(w, r, api.ErrCreateResource(fmt.Errorf(ErrCreateTopic+": %w", CreateTopic, err)))
		return
	}

	render.Status(r, http.StatusCreated)
	render.Render(w, r, NewTopicResponse(topic))

}
