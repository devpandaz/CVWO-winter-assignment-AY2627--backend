package users

import (
	"fmt"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"

	// "gorm.io/gorm"
	"golang.org/x/crypto/bcrypt"
)

func Create(db *database.Database, payload *payloads.SignUpRequest) error {
	var user models.User
	result := db.Where("name = ? OR email = ?", payload.Username, payload.Email).First(&user)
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
