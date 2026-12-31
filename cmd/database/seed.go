package main

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"

	// "golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func seed(db *database.Database) {

	db.Transaction(func(tx *gorm.DB) error {
		moderatorPermissions := []*models.Permission{
			{Name: "Everything", Description: "Full access including the ability to manage moderator access and permissions. "},
			{Name: "Config", Description: "Manage topic look and feel. "},
			{Name: "Posts & Comments", Description: "Take action on content. "},
		}
		tx.Create(moderatorPermissions)

		return nil
	})
}
