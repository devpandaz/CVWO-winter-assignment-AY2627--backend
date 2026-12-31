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
	EditPost = "posts.HandleEdit"

	ErrEditPost = "Failed to edit post in %s"
)

func HandleEdit(w http.ResponseWriter, r *http.Request) {
	// requestedTopic set by the TopicCtx middleware
	// requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)
	requestedPost := r.Context().Value("requestedPost").(*models.RetrievedPost)
	if requestedPost.UserID == nil {
		// post is already deleted
		render.Render(w, r, api.ErrInvalidRequest(EditPost, fmt.Errorf("Post has already been deleted.")))
	}

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	if *requestedPost.UserID != currentUserID {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrEditPost+": current user is not owner of post, cannot edit post", EditPost)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, EditPost))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	payload := &payloads.PostRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(EditPost, fmt.Errorf("%w", err)))
		return
	}

	err := posts.Edit(db, requestedPost, payload)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.EmptyResponse{})
}
