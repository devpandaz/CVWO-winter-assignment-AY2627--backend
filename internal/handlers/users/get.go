package users

import (
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/render"
)

const (
	GetUser = "users.HandleGet"

	ErrRetrieveUser = "Failed to retrieve user in %s"
)

func NewUserResponse(user *models.User) *payloads.UserResponse {
	resp := &payloads.UserResponse{User: user}

	return resp
}

func HandleGet(w http.ResponseWriter, r *http.Request) {

	// requestedUser set by the UserCtx middleware
	requestedUser := r.Context().Value("requestedUser").(*models.User)

	if err := render.Render(w, r, NewUserResponse(requestedUser)); err != nil {
		render.Render(w, r, api.ErrRender(err))
		return
	}
}
