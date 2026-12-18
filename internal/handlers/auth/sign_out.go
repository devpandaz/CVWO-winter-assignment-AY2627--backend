package auth

import (
	"fmt"
	"net/http"
	"time"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/refresh_tokens"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/handlers/common"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/utils"
	"github.com/go-chi/render"

	"log/slog"
)

const (
	SignOut = "auth.HandleSignOut"
)

func HandleSignOut(w http.ResponseWriter, r *http.Request) {
	refreshTokenCookie, err := r.Cookie("refresh_token")
	if err == nil {
		// got refresh_token cookie, revoke the refresh token in db

		db, ok := r.Context().Value("DB").(*database.Database)
		if !ok {
			render.Render(w, r, api.ErrRetrieveDatabase(fmt.Errorf(common.ErrRetrieveDatabase, SignUp)))
			return
		}

		refreshTokenHash, err := utils.HashToken(refreshTokenCookie.Value)
		if err != nil {
			slog.Error(err.Error())
			render.Render(w, r, api.ErrInternalServer)
			return
		}

		refreshTokenRecord, err := refresh_tokens.Get(db, refreshTokenHash, nil)
		if err == nil {
			// refresh token has record in db, revoke it if not already
			if refreshTokenRecord.RevokedAt == nil {
				// revoke
				result := db.Model(&refreshTokenRecord).Update("revoked_at", time.Now())
				if result.Error != nil {
					slog.Error(result.Error.Error())
					render.Render(w, r, api.ErrInternalServer)
					return
				}
			}
		}
	} else {
		fmt.Println("here?", err)
	}

	// clear refresh_token cookie, if any
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		HttpOnly: true,
		Secure:   utils.GetIsProd(),
		SameSite: http.SameSiteStrictMode,
		Path:     "/auth",
		MaxAge:   -1, // MaxAge < 0 means delete cookie now
	})

	// clear access_token cookie, if any
	http.SetCookie(w, &http.Cookie{
		Name:     "jwt", // as required by https://github.com/go-chi/jwtauth
		Value:    "",
		HttpOnly: true,
		Secure:   utils.GetIsProd(),
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
		MaxAge:   -1, // MaxAge < 0 means delete cookie now
	})

	render.Status(r, http.StatusNoContent)
	render.Render(w, r, &payloads.SignOutResponse{})
}
