package user

import (
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"

	"fmt"
	"log/slog"

	topicModeratorsDataAccess "github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/topic_moderators"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	topicModeratorsHandler "github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/topic_moderators"
	"github.com/go-chi/jwtauth/v5"
)

const (
	ListModeratingTopics = "user.HandleListModeratingTopics"

	ErrRetrieveModeratingTopics = "Failed to retrieve moderating topics in %s"
)

func HandleListModeratingTopics(w http.ResponseWriter, r *http.Request) {

	// requestedUser set by the UserCtx middleware
	requestedUser := r.Context().Value("requestedUser").(*models.User)

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	if requestedUser.ID != currentUserID {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRetrieveModeratingTopics+": current user is not viewing own profile, cannot show private info", ListModeratingTopics)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, ListModeratingTopics))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	moderatingTopics, err := topicModeratorsDataAccess.ListModeratingTopicsByCurrentUser(db, requestedUser)
	if err != nil {
		slog.Error(fmt.Sprintf(ErrRetrieveModeratingTopics+"%s", ListModeratingTopics, err.Error()))
		render.Render(w, r, api.ErrRetrieveResource)
		return
	}
	if err := render.RenderList(w, r, topicModeratorsHandler.NewTopicModeratorListResponse(moderatingTopics)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}
}
