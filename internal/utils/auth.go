package utils

import (
	"fmt"
	"net/http"
	"os"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/data_access/refresh_tokens"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"github.com/go-chi/chi/v5/middleware"

	"crypto/sha256"

	"time"

	"crypto/rand"

	"github.com/golang-jwt/jwt/v5"
)

const (
	AccessTokenTTL  = 0.5 * 60         // TTL of jwt = 15 minutes
	RefreshTokenTTL = 7 * 24 * 60 * 60 // TTL of refresh token (to refresh jwt) = 7 days
)

func HashToken(token string) (string, error) {
	h := sha256.New()
	_, err := h.Write([]byte(token))

	return fmt.Sprintf("%x", h.Sum(nil)), err
}

func CreateJTI() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", bytes), nil
}

type TokenClaims struct {
	UID uint `json:"uid"`
	jwt.RegisteredClaims
}

func CreateAccessToken(user *models.User) (string, error) {

	accessTokenClaims := TokenClaims{
		UID: user.ID,

		ExpiresAt: jwt.NewNumericDate(time.Now().Add(AccessTokenTTL * time.Second)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		NotBefore: jwt.NewNumericDate(time.Now()),
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessTokenClaims)
	ss, err := accessToken.SignedString([]byte(os.Getenv("ACCESS_TOKEN_SECRET")))
	return ss, err
}

func CreateRefreshToken(user *models.User, jti string) (string, error) {
	refreshTokenClaims := TokenClaims{
		UID: user.ID,

		ID:        jti,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(RefreshTokenTTL * time.Second)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		NotBefore: jwt.NewNumericDate(time.Now()),
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshTokenClaims)
	ss, err := refreshToken.SignedString([]byte(os.Getenv("REFRESH_TOKEN_SECRET")))
	return ss, err
}

func SetRefreshTokenCookie(w http.ResponseWriter, refreshToken string) {
	// store refresh token in cookie
	// w.Header().Add("Access-Control-Allow-Headers", "*")
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteNoneMode, // it's ok, refresh_token stored as a cookie is secure (jwt as a cookie is not), https://mannharleen.github.io/2020-04-10-handling-jwt-securely-part-2/
		Path:     "/auth/refresh-access-token",
		MaxAge:   RefreshTokenTTL,
	})
}

func SaveRefreshToken(db *database.Database, user *models.User, refreshToken string, jti string, ip string, userAgent string) error {
	// saves refresh token to db
	refreshTokenHash, err := HashToken(refreshToken)
	if err != nil {
		return err
	}
	err = refresh_tokens.Create(db, user, refreshTokenHash, jti, time.Now().Add(RefreshTokenTTL*time.Second), ip, userAgent)
	return err
}

func RotateRefreshToken(db *database.Database, refreshTokenRecord *models.RefreshToken, w http.ResponseWriter, r *http.Request) (string, error) {
	// revoke old refresh token

	newJTI, err := CreateJTI()
	if err != nil {
		return "", err
	}

	err = refresh_tokens.Rotate(db, refreshTokenRecord, newJTI)
	if err != nil {
		return "", err
	}

	// issue new access token and refresh token
	newAccessToken, err := CreateAccessToken(&refreshTokenRecord.User)
	if err != nil {
		return "", err
	}
	newRefreshToken, err := CreateRefreshToken(&refreshTokenRecord.User, newJTI)
	if err != nil {
		return "", err
	}
	err = SaveRefreshToken(db, &refreshTokenRecord.User, newRefreshToken, newJTI, middleware.GetClientIP(r.Context()), r.UserAgent())
	if err != nil {
		return "", err
	}

	SetRefreshTokenCookie(w, newRefreshToken)

	return newAccessToken, nil
}
