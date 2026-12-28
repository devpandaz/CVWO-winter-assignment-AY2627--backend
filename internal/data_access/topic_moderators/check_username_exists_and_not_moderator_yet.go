package topic_moderators

import (
	"fmt"
	"strings"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func CheckUsernameExistsAndNotModeratorYet(db *database.Database, topicName string, username string) (*models.User, error) {
	var requestedUser models.User
	// username is case-INsensitive for uniqueness
	res := db.Where("LOWER(name) = ?", strings.ToLower(username)).First(&requestedUser)
	if res.Error != nil {
		return nil, fmt.Errorf("Username does not exist")
	}

	_, err := GetUserModeratingRecord(db, topicName, requestedUser.ID)
	if err == nil {
		// user already moderator, cannot add as moderator again
		return nil, fmt.Errorf("User specified is already a moderator")
	}

	return &requestedUser, nil
}
