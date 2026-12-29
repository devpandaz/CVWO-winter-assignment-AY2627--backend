package auth

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/users"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/go-chi/render"

	"github.com/go-chi/jwtauth/v5"
)

const (
	ChangeUsername    = "auth.HandleChangeUsername"
	ErrChangeUsername = "Failed to change username in %s"
)

func HandleChangeUsername(w http.ResponseWriter, r *http.Request) {
	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, ChangeUsername))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	payload := &payloads.ChangeUsernameRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(ChangeUsername, fmt.Errorf("%w", err)))
		return
	}

	_, claims, _ := jwtauth.FromContext(r.Context())
	currentUserID := uint(claims["uid"].(float64))

	currentUser, err := users.GetByID(db, currentUserID)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	if currentUser.Name == payload.NewUsername {
		render.Render(w, r, api.ErrInvalidRequest(ChangeUsername, fmt.Errorf("New username must be different from previous one. ")))
		return
	}

	_, err = users.GetByUsername(db, payload.NewUsername, currentUserID)
	if err == nil {
		render.Render(w, r, api.ErrInvalidRequest(ChangeUsername, fmt.Errorf("New username is already taken. ")))
		return
	}

	err = users.ChangeUsername(db, currentUserID, payload)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusOK)
	render.Render(w, r, &payloads.ChangeUsernameResponse{NewUsername: payload.NewUsername})

}
