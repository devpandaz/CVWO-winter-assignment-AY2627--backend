package routes

import (
	"context"
	"fmt"
	"net/http"

	"log/slog"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/posts"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/jwtauth/v5"
	"github.com/go-chi/render"
)

// PostCtx middleware is used to load a Post object from
// the URL parameters passed through as the request. In case
// the Post could not be found, we stop here and return a 404.
func PostCtx(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		db, ok := r.Context().Value("DB").(*database.Database)
		if !ok {
			slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, "PostCtx middleware"))
			render.Render(w, r, api.ErrInternalServer)
			return
		}

		_, claims, _ := jwtauth.FromContext(r.Context())
		currentUserID := uint(claims["uid"].(float64))

		var requestedPost *models.RetrievedPost
		var err error

		if postID := chi.URLParam(r, "postID"); postID != "" {
			// pass in currentUserID to determine if user is banned from the topic
			requestedPost, err = posts.Get(db, postID, currentUserID)
		} else {
			render.Render(w, r, api.ErrResourceNotFound)
			return
		}
		if err != nil {
			render.Render(w, r, api.ErrResourceNotFound)
			return
		}

		ctx := context.WithValue(r.Context(), "requestedPost", requestedPost)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
