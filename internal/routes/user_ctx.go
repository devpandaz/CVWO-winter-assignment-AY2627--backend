package routes

import (
	"context"
	"fmt"
	"net/http"

	"log/slog"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/users"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/jwtauth/v5"
	"github.com/go-chi/render"
)

// UserCtx middleware is used to load a User object from
// the URL parameters passed through as the request. In case
// the User could not be found, we stop here and return a 404.
func UserCtx(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		db, ok := r.Context().Value("DB").(*database.Database)
		if !ok {
			slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, "UserCtx middleware"))
			render.Render(w, r, api.ErrInternalServer)
			return
		}

		var requestedUser *models.User
		var err error

		_, claims, _ := jwtauth.FromContext(r.Context())
		currentUserID := uint(claims["uid"].(float64))

		if userName := chi.URLParam(r, "userName"); userName != "" {
			// we pass currentUserID to determine if requestedUser is current user itself,
			// or current user is requesting public profile of other user
			requestedUser, err = users.GetByUsername(db, userName, currentUserID)
		} else {
			render.Render(w, r, api.ErrResourceNotFound)
			return
		}
		if err != nil {
			render.Render(w, r, api.ErrResourceNotFound)
			return
		}

		ctx := context.WithValue(r.Context(), "requestedUser", requestedUser)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
