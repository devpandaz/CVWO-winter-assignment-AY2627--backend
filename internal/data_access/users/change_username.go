package users

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/api/payloads"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func ChangeUsername(db *database.Database, uid uint, payload *payloads.ChangeUsernameRequest) error {
	result := db.Model(&models.User{}).Where("id = ?", uid).Update("name", payload.NewUsername)
	return result.Error
}
