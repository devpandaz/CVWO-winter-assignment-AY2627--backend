package users

import (
	"strings"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func GetByUsername(db *database.Database, username string) (*models.User, error) {
	var requestedUser models.User
	// username is case-INsensitive for uniqueness
	res := db.Where("LOWER(name) = ?", strings.ToLower(username)).Select("ID", "Name", "Email").First(&requestedUser)

	return &requestedUser, res.Error
}
