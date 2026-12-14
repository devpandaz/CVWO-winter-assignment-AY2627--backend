package users

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"gorm.io/gorm"
)

func List(db *gorm.DB) ([]models.User, error) {
	var users []models.User
	res := db.Find(&users)

	return users, res.Error
}
