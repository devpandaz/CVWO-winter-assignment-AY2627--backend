package user

import (
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"

	"fmt"
	"log/slog"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/comments"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/go-chi/jwtauth/v5"
)

const (
	ListComments = "user.HandleListComments"

	ErrRetrieveComments = "Failed to retrieve comments in %s"
)

func HandleListComments(w http.ResponseWriter, r *http.Request) {

	// requestedUser set by the UserCtx middleware
	requestedUser := r.Context().Value("requestedUser").(*models.User)

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, ListComments))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	comments, err := comments.ListByUser(db, requestedUser, currentUserID)
	if err != nil {
		slog.Error(fmt.Sprintf(ErrRetrieveComments+"%s", ListComments, err.Error()))
		render.Render(w, r, api.ErrRetrieveResource)
		return
	}
	if err := render.RenderList(w, r, common.NewCommentListResponse(comments)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}

}
