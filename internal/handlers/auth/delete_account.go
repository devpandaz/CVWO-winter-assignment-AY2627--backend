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
	"golang.org/x/crypto/bcrypt"
)

const (
	DeleteAccount    = "auth.HandleDeleteAccount"
	ErrDeleteAccount = "Failed to delete account in %s"
)

func HandleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		slog.Error(fmt.Sprintf(common.ErrRetrieveDatabase, DeleteAccount))
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	payload := &payloads.DeleteAccountRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(DeleteAccount, fmt.Errorf("%w", err)))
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
	err = bcrypt.CompareHashAndPassword([]byte(currentUser.Password), []byte(payload.Password))
	if err != nil {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf("Incorrect password")))
		return
	}

	err = users.Delete(db, currentUserID)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.EmptyResponse{})

}
