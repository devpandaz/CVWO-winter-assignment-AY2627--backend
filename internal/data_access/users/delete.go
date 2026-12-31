package users

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func Delete(db *database.Database, uid uint) error {
	result := db.Delete(&models.User{}, uid)
	return result.Error
}
