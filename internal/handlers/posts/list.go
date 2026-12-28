package posts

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
	ListPosts = "posts.HandleList"

	ErrRetrievePosts = "Failed to retrieve posts in %s"
)

func HandleList(w http.ResponseWriter, r *http.Request) {

	// requestedTopic set by the TopicCtx middleware
	requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, ListPosts))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	posts, err := posts.ListByTopic(db, requestedTopic, currentUserID)
	if err != nil {
		slog.Error(fmt.Sprintf(ErrRetrievePosts+"%s", ListPosts, err.Error()))
		render.Render(w, r, api.ErrRetrieveResource)
		return
	}
	if err := render.RenderList(w, r, common.NewPostListResponse(posts)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}

}
