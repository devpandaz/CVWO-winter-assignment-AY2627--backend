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
	ListDownvotedComments = "user.HandleListDownvotedComments"

	ErrRetrieveDownvotedComments = "Failed to retrieve downvoted comments in %s"
)

func HandleListDownvotedComments(w http.ResponseWriter, r *http.Request) {

	// requestedUser set by the UserCtx middleware
	requestedUser := r.Context().Value("requestedUser").(*models.User)

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	if requestedUser.ID != currentUserID {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRetrieveDownvotedComments+": current user is not viewing own profile, cannot show private info", ListDownvotedComments)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, ListDownvotedComments))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	downvotedComments, err := comments.ListVotedByCurrentUser(db, requestedUser, false) // false for downvoted
	if err != nil {
		slog.Error(fmt.Sprintf(ErrRetrieveComments+"%s", ListDownvotedComments, err.Error()))
		render.Render(w, r, api.ErrRetrieveResource)
		return
	}
	if err := render.RenderList(w, r, common.NewCommentListResponse(downvotedComments)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}

}
