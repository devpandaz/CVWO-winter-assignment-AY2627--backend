package routes

import (
	"context"
	"fmt"
	"net/http"

	"log/slog"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/comments"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/jwtauth/v5"
	"github.com/go-chi/render"
)

// CommentCtx middleware is used to load a Comment object from
// the URL parameters passed through as the request. In case
// the Comment could not be found, we stop here and return a 404.
func CommentCtx(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		db, ok := r.Context().Value("DB").(*database.Database)
		if !ok {
			slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, "CommentCtx middleware"))
			render.Render(w, r, api.ErrInternalServer)
			return
		}

		_, claims, _ := jwtauth.FromContext(r.Context())
		currentUserID := uint(claims["uid"].(float64))

		var requestedComment *models.RetrievedComment
		var err error

		if commentID := chi.URLParam(r, "commentID"); commentID != "" {
			requestedComment, err = comments.Get(db, commentID, currentUserID)
		} else {
			render.Render(w, r, api.ErrResourceNotFound)
			return
		}
		if err != nil {
			render.Render(w, r, api.ErrResourceNotFound)
			return
		}

		ctx := context.WithValue(r.Context(), "requestedComment", requestedComment)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
