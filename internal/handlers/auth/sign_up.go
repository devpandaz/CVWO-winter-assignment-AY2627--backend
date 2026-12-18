package auth

import (
	"fmt"
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/users"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/go-chi/render"
)

const (
	SignUp        = "auth.HandleSignUp"
	ErrCreateUser = "Failed to create user in %s"
)

func HandleSignUp(w http.ResponseWriter, r *http.Request) {
	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		render.Render(w, r, api.ErrRetrieveDatabase(fmt.Errorf(common.ErrRetrieveDatabase, SignUp)))
		return
	}

	payload := &payloads.SignUpRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(fmt.Errorf(common.ErrInvalidRequest+": %w", SignUp, err)))
		return
	}

	err := users.Create(db, payload)
	if err != nil {
		render.Render(w, r, api.ErrCreateResource(fmt.Errorf(ErrCreateUser+": %w", SignUp, err)))
		return
	}

	render.Status(r, http.StatusCreated)
	render.Render(w, r, &payloads.SignUpResponse{StatusText: "User created successfully."})

}
