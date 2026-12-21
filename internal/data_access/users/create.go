package users

import (
	"fmt"
	"strings"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"

	// "gorm.io/gorm"
	"golang.org/x/crypto/bcrypt"
)

func Create(db *database.Database, payload *payloads.SignUpRequest) error {
	var user models.User
	// username and email are case-INsensitive for uniqueness
	result := db.Where("LOWER(name) = ? OR LOWER(email) = ?", strings.ToLower(payload.Username), strings.ToLower(payload.Email)).First(&user)
	if result.Error == nil {
		// found user with existing username or email
		return fmt.Errorf("Username or Email already in use")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(payload.Password), 10)
	if err != nil {
		return err
	}

	user.Name = payload.Username
	user.Email = payload.Email
	user.Password = string(passwordHash)

	result = db.Create(&user)
	if result.Error != nil {
		return result.Error
	}

	return nil
}
