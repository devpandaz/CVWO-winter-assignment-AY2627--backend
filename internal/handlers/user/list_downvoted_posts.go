package user

import (
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"

	"fmt"
	"log/slog"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/posts"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/go-chi/jwtauth/v5"
)

const (
	ListDownvotedPosts = "user.HandleListDownvotedPosts"

	ErrRetrieveDownvotedPosts = "Failed to retrieve downvoted posts in %s"
)

func HandleListDownvotedPosts(w http.ResponseWriter, r *http.Request) {

	// requestedUser set by the UserCtx middleware
	requestedUser := r.Context().Value("requestedUser").(*models.User)

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	if requestedUser.ID != currentUserID {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRetrieveDownvotedPosts+": current user is not viewing own profile, cannot show private info", ListDownvotedPosts)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, ListDownvotedPosts))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	downvotedPosts, err := posts.ListVotedByCurrentUser(db, requestedUser, false) // false for downvoted
	if err != nil {
		slog.Error(fmt.Sprintf(ErrRetrievePosts+"%s", ListDownvotedPosts, err.Error()))
		render.Render(w, r, api.ErrRetrieveResource)
		return
	}
	if err := render.RenderList(w, r, common.NewPostListResponse(downvotedPosts)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}

}
