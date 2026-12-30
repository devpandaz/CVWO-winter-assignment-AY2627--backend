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
	DeletePost = "posts.HandleDelete"

	ErrDeletePost = "Failed to delete post in %s"
)

func HandleDelete(w http.ResponseWriter, r *http.Request) {
	// requestedTopic set by the TopicCtx middleware
	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)
	requestedPost := r.Context().Value("requestedPost").(*models.RetrievedPost)

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	if *requestedPost.UserID != currentUserID {
		// current user not owner of post, but might be moderator with "Posts & Comments" permission, can delete if so

		if requestedTopic.ModerationsByCurrentUser != nil {
			hasPostsAndCommentsPermission := false
			for _, permission := range requestedTopic.ModerationsByCurrentUser {
				if permission.Name == "Posts & Comments" || permission.Name == "Everything" {
					hasPostsAndCommentsPermission = true
					break
				}
			}

			if !hasPostsAndCommentsPermission {
				render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrDeletePost+": current user is not owner of post, but is moderator, but does not have 'Posts & Comments' permission, cannot delete post", DeletePost)))
				return
			}
		} else {
			render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrDeletePost+": current user is not owner of post, and is not moderator, cannot delete post", DeletePost)))
			return
		}

	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, DeletePost))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	payload := &payloads.EmptyRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(DeletePost, fmt.Errorf("%w", err)))
		return
	}

	err := posts.Delete(db, requestedPost)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.EmptyResponse{})
}
