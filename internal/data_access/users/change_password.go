package users

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"

	// "gorm.io/gorm"
	"golang.org/x/crypto/bcrypt"
)

func ChangePassword(db *database.Database, uid uint, payload *payloads.ChangePasswordRequest) error {
	newPasswordHash, err := bcrypt.GenerateFromPassword([]byte(payload.NewPassword), 10)
	if err != nil {
		return err
	}
	result := db.Model(&models.User{}).Where("id = ?", uid).Update("password", string(newPasswordHash))
	return result.Error
}
