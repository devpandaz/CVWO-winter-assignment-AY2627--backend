package comments

import (
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"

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
	ListComments = "comments.HandleList"

	ErrRetrieveComments = "Failed to retrieve comments in %s"
)

func NewCommentResponse(comment *models.RetrievedComment) *payloads.CommentResponse {
	resp := &payloads.CommentResponse{RetrievedComment: comment}

	return resp
}

func NewCommentListResponse(comments []*models.RetrievedComment) []render.Renderer {
	list := []render.Renderer{}
	for _, comment := range comments {
		list = append(list, NewCommentResponse(comment))
	}
	return list
}

func HandleList(w http.ResponseWriter, r *http.Request) {

	// requestedTopic set by the TopicCtx middleware
	// requestedTopic := r.Context().Value("requestedTopic").(*models.RetrievedTopic)
	requestedPost := r.Context().Value("requestedPost").(*models.RetrievedPost)

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, ListComments))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	commentsCount, comments, err := comments.List(db, requestedPost, currentUserID)
	if err != nil {
		slog.Error(fmt.Sprintf(ErrRetrieveComments+"%s", ListComments, err.Error()))
		render.Render(w, r, api.ErrRetrieveResource)
		return
	}
	if err := render.Render(w, r, &payloads.ListCommentsResponse{Count: commentsCount, Comments: NewCommentListResponse(comments)}); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}

}
