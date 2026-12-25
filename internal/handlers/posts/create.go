package posts

import (
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"

	"fmt"
	"log/slog"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/posts"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/go-chi/jwtauth/v5"
)

const (
	CreatePost = "posts.HandleCreate"

	ErrCreatePost = "Failed to create post in %s"
)

func HandleCreate(w http.ResponseWriter, r *http.Request) {
	// requestedTopic set by the TopicCtx middleware
	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, CreatePost))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	payload := &payloads.PostRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(CreatePost, fmt.Errorf("%w", err)))
		return
	}

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	newPostRecord, err := posts.CreatePost(db, requestedTopic, currentUserID, payload)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusCreated)
	render.Render(w, r, &payloads.PostResponse{RetrievedPost: &models.RetrievedPost{Post: newPostRecord}})
}
