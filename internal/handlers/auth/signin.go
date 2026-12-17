package auth

import (
	"fmt"
	"net/http"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/dataaccess/users"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/go-chi/render"
)

const (
	SignIn = "auth.HandleSignIn"
)

func HandleSignIn(w http.ResponseWriter, r *http.Request) {
	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		render.Render(w, r, api.ErrRetrieveDatabase(fmt.Errorf(common.ErrRetrieveDatabase, SignUp)))
		return
	}

	payload := &payloads.SignInRequest{}
	// to be continued: follow freeCodeCamp post to implement jwt auth,
	// then implement password reset (refer betterauth for template), email verification (refer betterauth for template), social media login (use coreos/go-oidc)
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
	render.Render(w, r, &payloads.SignUpResponse{StatusText: "User created successfully"})

}
