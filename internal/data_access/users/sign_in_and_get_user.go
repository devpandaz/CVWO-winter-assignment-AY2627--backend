package users

import (
	"fmt"
	"strings"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"

	"golang.org/x/crypto/bcrypt"
)

func SignInAndGetUser(db *database.Database, payload *payloads.SignInRequest) (*models.User, error) {
	var user models.User
	// username is case-INsensitive for uniqueness
	result := db.Where("LOWER(name) = ?", strings.ToLower(payload.Username)).First(&user)
	if result.Error != nil {
		// cant find user with this username
		return nil, fmt.Errorf("Invalid credentials")
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(payload.Password))
	if err != nil {
		return nil, fmt.Errorf("Invalid credentials")
	}

	return &user, nil
}
