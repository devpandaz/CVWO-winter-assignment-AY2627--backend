package refresh_tokens

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"gorm.io/gorm"
)

func Get(db *database.Database, refreshTokenHash string, jti *string) (*models.RefreshToken, error) {
	var refreshTokenRecord models.RefreshToken
	var result *gorm.DB
	if jti != nil {
		// search with both token_hash and jti
		result = db.Where("token_hash = ? AND jti = ?", refreshTokenHash, *jti).Preload("User").First(&refreshTokenRecord)
	} else {
		// search with token_hash only
		result = db.Where("token_hash = ?", refreshTokenHash).First(&refreshTokenRecord)
	}

	return &refreshTokenRecord, result.Error
}
