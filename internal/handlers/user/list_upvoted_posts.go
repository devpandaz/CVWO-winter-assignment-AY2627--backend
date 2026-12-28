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
	ListUpvotedPosts = "user.HandleListUpvotedPosts"

	ErrRetrieveUpvotedPosts = "Failed to retrieve upvoted posts in %s"
)

func HandleListUpvotedPosts(w http.ResponseWriter, r *http.Request) {

	// requestedUser set by the UserCtx middleware
	requestedUser := r.Context().Value("requestedUser").(*models.User)

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	if requestedUser.ID != currentUserID {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRetrieveUpvotedPosts+": current user is not viewing own profile, cannot show private info", ListUpvotedPosts)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, ListUpvotedPosts))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	upvotedPosts, err := posts.ListVotedByCurrentUser(db, requestedUser, true) // true for upvoted
	if err != nil {
		slog.Error(fmt.Sprintf(ErrRetrievePosts+"%s", ListUpvotedPosts, err.Error()))
		render.Render(w, r, api.ErrRetrieveResource)
		return
	}
	if err := render.RenderList(w, r, common.NewPostListResponse(upvotedPosts)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}

}
