package users

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"gorm.io/gorm"
)

func GetByID(db *database.Database, uid uint) (*models.User, error) {
	var requestedUser models.User
	var res *gorm.DB
	res = db.First(&requestedUser, uid)

	return &requestedUser, res.Error
}
