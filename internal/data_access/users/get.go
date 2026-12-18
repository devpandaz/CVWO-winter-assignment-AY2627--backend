package users

import (
	"fmt"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"

	"golang.org/x/crypto/bcrypt"
)

func Get(db *database.Database, payload *payloads.SignInRequest) (*models.User, error) {
	var user models.User
	result := db.Where("name = ?", payload.Username).First(&user)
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
