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
	ListUpvotedComments = "user.HandleListUpvotedComments"

	ErrRetrieveUpvotedComments = "Failed to retrieve upvoted comments in %s"
)

func HandleListUpvotedComments(w http.ResponseWriter, r *http.Request) {

	// requestedUser set by the UserCtx middleware
	requestedUser := r.Context().Value("requestedUser").(*models.User)

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	if requestedUser.ID != currentUserID {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRetrieveUpvotedComments+": current user is not viewing own profile, cannot show private info", ListUpvotedComments)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, ListUpvotedComments))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	upvotedComments, err := comments.ListVotedByCurrentUser(db, requestedUser, true) // true for upvoted
	if err != nil {
		slog.Error(fmt.Sprintf(ErrRetrieveComments+"%s", ListUpvotedComments, err.Error()))
		render.Render(w, r, api.ErrRetrieveResource)
		return
	}
	if err := render.RenderList(w, r, common.NewCommentListResponse(upvotedComments)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}

}
