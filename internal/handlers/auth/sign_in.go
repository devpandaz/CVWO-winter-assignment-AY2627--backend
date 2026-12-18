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
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/utils"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

const (
	SignIn     = "auth.HandleSignIn"
	ErrGetUser = "Failed to get user in %s"
)

func HandleSignIn(w http.ResponseWriter, r *http.Request) {
	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		render.Render(w, r, api.ErrRetrieveDatabase(fmt.Errorf(common.ErrRetrieveDatabase, SignIn)))
		return
	}

	payload := &payloads.SignInRequest{}
	if err := render.Bind(r, payload); err != nil {
		render.Render(w, r, api.ErrInvalidRequest(fmt.Errorf(common.ErrInvalidRequest+": %w", SignIn, err)))
		return
	}

	user, err := users.Get(db, payload)
	if err != nil {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrGetUser+": %w", SignIn, err)))
		return
	}

	accessToken, err := utils.CreateAccessToken(user)
	if err != nil {
		slog.Error(fmt.Errorf("failed to generate access token upon sign in: %w", err).Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	utils.SetAccessTokenCookie(w, accessToken)

	jti, err := utils.CreateJTI()
	if err != nil {
		slog.Error(fmt.Errorf("failed to generate JTI for refresh token: %w", err).Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	refreshToken, err := utils.CreateRefreshToken(user, jti)
	if err != nil {
		slog.Error(fmt.Errorf("failed to generate refresh token (to refresh JWT) upon sign in: %w", err).Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	err = utils.SaveRefreshToken(db, user, refreshToken, jti, middleware.GetClientIP(r.Context()), r.UserAgent())
	if err != nil {
		slog.Error(fmt.Errorf("failed to persist refresh token to db upon sign in: %w", err).Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	utils.SetRefreshTokenCookie(w, refreshToken)

	render.Status(r, http.StatusOK)
	render.Render(w, r, &payloads.SignInResponse{StatusText: "Signed in successfully."})
}
