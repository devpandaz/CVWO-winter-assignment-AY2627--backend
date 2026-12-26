package comments

import (
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"

	"fmt"
	"log/slog"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/comments"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/go-chi/jwtauth/v5"
)

const (
	RemoveDownvoteOfComment = "comments.HandleRemoveDOwnvote"

	ErrRemoveDownvoteOfComment = "Failed to remove downvote of comment in %s"
)

func HandleRemoveDownvote(w http.ResponseWriter, r *http.Request) {
	// requestedTopic set by the TopicCtx middleware
	// requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)
	requestedComment := r.Context().Value("requestedComment").(*models.RetrievedComment)

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, RemoveDownvoteOfComment))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	payload := &payloads.EmptyRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(RemoveDownvoteOfComment, fmt.Errorf("%w", err)))
		return
	}

	err := comments.RemoveDownvoteOfComment(db, requestedComment, currentUserID)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.EmptyResponse{})
}
