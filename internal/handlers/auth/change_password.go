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

	"golang.org/x/crypto/bcrypt"

	"github.com/go-chi/jwtauth/v5"
)

const (
	ChangePassword    = "auth.HandleChangePassword"
	ErrChangePassword = "Failed to change password in %s"
)

func HandleChangePassword(w http.ResponseWriter, r *http.Request) {
	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, ChangePassword))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	payload := &payloads.ChangePasswordRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(SignUp, fmt.Errorf("%w", err)))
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

	err = bcrypt.CompareHashAndPassword([]byte(currentUser.Password), []byte(payload.OldPassword))
	if err != nil {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf("Incorrect old password")))
		return
	}

	err = users.ChangePassword(db, currentUserID, payload)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.ChangePasswordResponse{})

}
