package auth

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/utils"
	"github.com/go-chi/render"

	"github.com/golang-jwt/jwt/v5"
)

const (
	RefreshAccessToken = "auth.HandleRefreshAccessToken"

	ErrRefreshAccessToken = "Failed to refresh access token in %s"
)

func HandleRefreshAccessToken(w http.ResponseWriter, r *http.Request) {

	refreshTokenCookie, err := r.Cookie("refresh_token")
	if err != nil {
		render.Render(w, r, api.ErrInvalidRequest(fmt.Errorf(common.ErrInvalidRequest+": no refresh_token cookie provided", RefreshAccessToken)))
		return
	}

	refreshToken, err := jwt.ParseWithClaims(refreshTokenCookie.Value, &utils.TokenClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(os.Getenv("REFRESH_TOKEN_SECRET")), nil
	})
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRefreshAccessToken+": invalid or expired refresh token", RefreshAccessToken)))
		return
	}
	claims, ok := refreshToken.Claims.(*utils.TokenClaims)
	if ok {
		// fmt.Println("claims.UID:", claims.UID)
	} else {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRefreshAccessToken+": invalid or expired refresh token", RefreshAccessToken)))
		return
	}

	db, ok := r.Context().Value("DB").(*database.Database)
	if !ok {
		render.Render(w, r, api.ErrRetrieveDatabase(fmt.Errorf(common.ErrRetrieveDatabase, SignIn)))
		return
	}

	refreshTokenHash, err := utils.HashToken(refreshToken.Raw)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	var refreshTokenRecord models.RefreshToken
	result := db.Where("token_hash = ? AND jti = ?", refreshTokenHash, claims.ID).Preload("User").First(&refreshTokenRecord)
	if result.Error != nil {
		// cant find this refresh token record in db
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRefreshAccessToken+": refresh token not recognised", RefreshAccessToken)))
		return
	}

	if refreshTokenRecord.RevokedAt != nil {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRefreshAccessToken+": refresh token revoked", RefreshAccessToken)))
		return
	}

	if refreshTokenRecord.ExpiresAt.Before(time.Now()) {
		render.Render(w, r, api.ErrUnauthorized(fmt.Errorf(ErrRefreshAccessToken+": refresh token expired", RefreshAccessToken)))
		return
	}

	err = utils.RotateRefreshToken(db, &refreshTokenRecord, w, r)
	if err != nil {
		slog.Error(err.Error())
		render.Render(w, r, api.ErrInternalServer)
		return
	}

	render.Status(r, http.StatusOK)
	render.Render(w, r, &payloads.RefreshAccessTokenResponse{StatusText: "Access token refreshed successfully."})
}
