package routes

import (
	"context"
	"fmt"
	"net/http"

	"log/slog"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/topics"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/jwtauth/v5"
	"github.com/go-chi/render"
)

// TopicCtx middleware is used to load a Topic object from
// the URL parameters passed through as the request. In case
// the Topic could not be found, we stop here and return a 404.
func TopicCtx(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		db, ok := r.Context().Value("DB").(*database.Database)
		if !ok {
			slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, "TopicCtx middleware"))
			render.Render(w, r, api.ErrInternalServer)
			return
		}

		var requestedTopic *models.RetrievedTopic
		var err error

		_, claims, _ := jwtauth.FromContext(r.Context())
		currentUserID := uint(claims["uid"].(float64))

		if topicName := chi.URLParam(r, "topicName"); topicName != "" {
			// pass in currentUserID to determine if user is banned from the topic
			requestedTopic, err = topics.GetByName(db, topicName, currentUserID)
		} else {
			render.Render(w, r, api.ErrResourceNotFound)
			return
		}
		if err != nil {
			render.Render(w, r, api.ErrResourceNotFound)
			return
		}

		ctx := context.WithValue(r.Context(), "requestedTopic", requestedTopic)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
