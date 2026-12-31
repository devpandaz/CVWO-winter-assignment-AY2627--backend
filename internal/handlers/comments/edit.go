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
	EditComment = "comments.HandleEdit"

	ErrEditComment = "Failed to edit comment in %s"
)

func HandleEdit(w http.ResponseWriter, r *http.Request) {
	// requestedTopic set by the TopicCtx middleware
	// requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)
	// requestedPost := r.Context().Value("requestedPost").(*models.RetrievedPost)
	requestedComment := r.Context().Value("requestedComment").(*models.RetrievedComment)
	if requestedComment.UserID == nil {
		// post is already deleted
		render.Render(w, r, api.ErrInvalidRequest(EditComment, fmt.Errorf("Comment has already been deleted.")))
	}

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	if *requestedComment.UserID != currentUserID {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrEditComment+": current user is not owner of comment, cannot edit comment", EditComment)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, EditComment))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	payload := &payloads.CommentRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(EditComment, fmt.Errorf("%w", err)))
		return
	}

	err := comments.EditComment(db, requestedComment, payload)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.EmptyResponse{})
}
