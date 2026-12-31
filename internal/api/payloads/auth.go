package payloads

import (
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	// "github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

// ======
// Request and Response payloads for the REST api
// The payloads embed the data model objects.
// ======

func validateUsername(username string) error {
	if l := len(username); l < 3 || l > 20 {
		return fmt.Errorf("Username must have length 3 - 20 (inclusive), got %v", l)
	}
	if matched, err := regexp.Match("^[a-zA-Z0-9_-]+$", []byte(username)); !matched || err != nil {
		return errors.New("Username: Only letters, numbers, hyphens and underscore are allowed")
	}
	return nil
}

func validatePassword(password string) error {
	if l := len(password); l < 8 || l > 72 {
		return fmt.Errorf("Password must have length 8 - 72 (inclusive), got %v", l)
	}
	return nil
}

// SignUpRequest is the request payload for auth/sign-up
type SignUpRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *SignUpRequest) Bind(r *http.Request) error {

	// now validate username
	a.Username = strings.TrimSpace(a.Username)
	err := validateUsername(a.Username)
	if err != nil {
		return err
	}

	// now validate email
	a.Email = strings.TrimSpace(a.Email)
	_, err = mail.ParseAddress(a.Email)
	if err != nil {
		return errors.New("Invalid email")
	}

	// now validate password
	err = validatePassword(a.Password)
	if err != nil {
		return err
	}

	return nil
}

// SignUpResponse is the response payload for auth/sign-up
type SignUpResponse struct {
	StatusText string `json:"status"` // user-level status message
}

func (rd *SignUpResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire
	return nil
}

// SignInRequest is the request payload for auth/sign-in
type SignInRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a *SignInRequest) Bind(r *http.Request) error {

	// now validate username
	a.Username = strings.TrimSpace(a.Username)
	err := validateUsername(a.Username)
	if err != nil {
		return err
	}

	// now validate password
	err = validatePassword(a.Password)
	if err != nil {
		return err
	}

	return nil
}

// SignInResponse is the response payload for auth/sign-in
type SignInResponse struct {
	StatusText  string `json:"status"` // user-level status message
	Username    string `json:"username"`
	AccessToken string `json:"accessToken"`
}

func (rd *SignInResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire
	return nil
}

// RefreshAccessTokenResponse is the response payload for auth/refresh-access-token
type RefreshAccessTokenResponse struct {
	StatusText     string `json:"status"` // user-level status message
	Username       string `json:"username"`
	NewAccessToken string `json:"newAccessToken"`
}

func (rd *RefreshAccessTokenResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire
	return nil
}

// ChangePasswordRequest is the request payload for auth/change-password
type ChangePasswordRequest struct {
	OldPassword      string `json:"oldPassword"`
	NewPassword      string `json:"newPassword"`
	NewPasswordAgain string `json:"newPasswordAgain"`
}

func (a *ChangePasswordRequest) Bind(r *http.Request) error {

	// now validate password
	err := validatePassword(a.OldPassword)
	if err != nil {
		return fmt.Errorf("Old %w", err)
	}
	err = validatePassword(a.NewPassword)
	if err != nil {
		return fmt.Errorf("New %w", err)
	}
	err = validatePassword(a.NewPasswordAgain)
	if err != nil {
		return fmt.Errorf("New (again) %w", err)
	}
	if a.NewPassword != a.NewPasswordAgain {
		return fmt.Errorf("New passwords do not match")
	}
	if a.NewPassword == a.OldPassword {
		return fmt.Errorf("New password cannot be same as old password")
	}

	return nil
}

type ChangeUsernameRequest struct {
	NewUsername string `json:"newUsername"`
}

func (a *ChangeUsernameRequest) Bind(r *http.Request) error {

	// now validate new username
	a.NewUsername = strings.TrimSpace(a.NewUsername)
	err := validateUsername(a.NewUsername)
	if err != nil {
		return err
	}

	return nil
}

type ChangeUsernameResponse struct {
	NewUsername string `json:"newUsername"`
}

func (rd *ChangeUsernameResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// Pre-processing before a response is marshalled and sent across the wire
	return nil
}

type DeleteAccountRequest struct {
	Password string `json:"password"`
}

func (a *DeleteAccountRequest) Bind(r *http.Request) error {

	// now validate password
	err := validatePassword(a.Password)
	if err != nil {
		return err
	}

	return nil
}
