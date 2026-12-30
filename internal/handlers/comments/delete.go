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
	DeleteComment = "comments.HandleDelete"

	ErrDeleteComment = "Failed to delete comment in %s"
)

func HandleDelete(w http.ResponseWriter, r *http.Request) {
	// requestedTopic set by the TopicCtx middleware
	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)
	// requestedPost := r.Context().Value("requestedPost").(*models.RetrievedPost)
	requestedComment := r.Context().Value("requestedComment").(*models.RetrievedComment)

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	if *requestedComment.UserID != currentUserID {
		// current user not owner of comment, but might be moderator with "Posts & Comments" permission, can delete if so

		if requestedTopic.ModerationsByCurrentUser != nil {
			hasPostsAndCommentsPermission := false
			for _, permission := range requestedTopic.ModerationsByCurrentUser {
				if permission.Name == "Posts & Comments" || permission.Name == "Everything" {
					hasPostsAndCommentsPermission = true
					break
				}
			}

			if !hasPostsAndCommentsPermission {
				render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrDeleteComment+": current user is not owner of comment, but is moderator, but does not have 'Posts & Comments' permission, cannot delete comment", DeleteComment)))
				return
			}
		} else {
			render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrDeleteComment+": current user is not owner of comment, and is not moderator, cannot delete comment", DeleteComment)))
			return
		}

	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, DeleteComment))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	payload := &payloads.EmptyRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(DeleteComment, fmt.Errorf("%w", err)))
		return
	}

	err := comments.DeleteComment(db, requestedComment)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.EmptyResponse{})
}
