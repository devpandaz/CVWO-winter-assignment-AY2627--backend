package topics

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	topics "github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/topics"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/jwtauth/v5"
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
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, CreateTopic))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	payload := &payloads.TopicRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(CreateTopic, fmt.Errorf("%w", err)))
		return
	}

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	_, err := topics.GetByName(db, payload.Name, currentUserID)
	if err == nil {
		// existing topic with same name already found
		render.Render(w, r, api.ErrInvalidRequest(CreateTopic, fmt.Errorf("Topic name is already taken")))
		return
	}

	topic, err := topics.Create(db, payload.Topic, currentUserID)
	if err != nil {
		slog.Error(fmt.Errorf(ErrCreateTopic+": %w", CreateTopic, err).Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusCreated)
	render.Render(w, r, NewTopicResponse(&models.RetrievedTopic{Topic: topic}))

}
