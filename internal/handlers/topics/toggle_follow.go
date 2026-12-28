package topics

// import (
// 	"fmt"
// 	"log/slog"
// 	"net/http"

// 	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"

// 	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
// 	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/topics"
// 	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
// 	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
// 	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
// 	"github.com/go-chi/render"

// 	"github.com/go-chi/jwtauth/v5"
// )

// const (
// 	FollowTopic = "topics.HandleFollow"

// 	ErrFollowTopic = "Failed to follow topic in %s"
// )

// func HandleToggleFollow(w http.ResponseWriter, r *http.Request) {

// 	// requestedTopic set by the TopicCtx middleware
// 	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)

// 	db, ok := r.Context().Value("DB").(*database.Database)
// 	if !ok {
// 		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, FollowTopic))
// 		render.Render(w, r, api.ErrInternalServer)
// 		return
// 	}
// 	_, claims, _ := jwtauth.FromContext(r.Context())
// 	currentUserID := uint(claims["uid"].(float64))

// 	err := topics.ToggleFollow(db, requestedTopic, currentUserID)
// 	if err != nil {
// 		slog.Error(err.Error())
// 		render.Render(w, r, api.ErrInternalServer)
// 		return
// 	}

// 	render.Status(r, http.StatusNoContent)
// 	render.Render(w, r, &payloads.EmptyResponse{})
// }
