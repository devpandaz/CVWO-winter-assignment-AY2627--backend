package posts

import (
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"
)

const (
	GetPost = "posts.HandleGet"

	ErrRetrievePost = "Failed to retrieve post in %s"
)

func HandleGet(w http.ResponseWriter, r *http.Request) {

	// requestedPost set by the TopicCtx middleware
	requestedPost := r.Context().Value("requestedPost").(*models.RetrievedPost)

	if err := render.Render(w, r, common.NewPostResponse(requestedPost)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}
}
