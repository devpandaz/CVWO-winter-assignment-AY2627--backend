package users

import (
	"strings"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"gorm.io/gorm"
)

func GetByUsername(db *database.Database, username string, currentUserID uint) (*models.User, error) {
	// currentUserID is to determine if requestedUser is current user itself,
	// or current user is requesting public profile of other user

	var requestedUser models.User
	var res *gorm.DB
	// username is case-INsensitive for uniqueness
	res = db.Where("LOWER(name) = ?", strings.ToLower(username)).Select("id").First(&requestedUser)
	if res.Error != nil {
		return nil, res.Error
	}

	if requestedUser.ID == currentUserID {
		// current user is requesting own profile
		// include username and email only
		res = db.Select("Name", "Email").First(&requestedUser, currentUserID)
	} else {
		// current user is requesting public profile of other user, include username only
		res = db.Select("Name").First(&requestedUser, requestedUser.ID)
	}

	return &requestedUser, res.Error
}
