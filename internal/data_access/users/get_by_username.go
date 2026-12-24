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
		// current user is requesting own profile, include everything (for now)
		// hide password hash, preload everything (for now)
		res = db.Omit("Password").Preload("Posts").Preload("Comments").Preload("ModeratingTopics").Preload("FollowedTopics").First(&requestedUser, currentUserID)
	} else {
		// current user is requesting public profile of other user, include username, posts, and comments only
		// only name, post and comments
		res = db.Select("Name").Preload("Posts").Preload("Comments").First(&requestedUser, requestedUser.ID)
	}

	return &requestedUser, res.Error
}
