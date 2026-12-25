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
	RemoveDownvoteOfPost = "posts.HandleRemoveDOwnvote"

	ErrRemoveDownvoteOfPost = "Failed to remove downvote of post in %s"
)

func HandleRemoveDownvote(w http.ResponseWriter, r *http.Request) {
	// requestedTopic set by the TopicCtx middleware
	// requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)
	requestedPost := r.Context().Value("requestedPost").(*models.RetrievedPost)

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, RemoveDownvoteOfPost))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	payload := &payloads.EmptyRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(RemoveDownvoteOfPost, fmt.Errorf("%w", err)))
		return
	}

	err := posts.RemoveDownvoteOfPost(db, requestedPost, currentUserID)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.EmptyResponse{})
}
