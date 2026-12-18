package refresh_tokens

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"

	"time"
)

func Create(db *database.Database, user *models.User, refreshTokenHash string, jti string, expiresAt time.Time, ip string, userAgent string) error {

	result := db.Create(&models.RefreshToken{
		UserID:    user.ID,
		TokenHash: refreshTokenHash,
		JTI:       jti,
		ExpiresAt: expiresAt,
		IP:        ip,
		UserAgent: userAgent,
	})

	return result.Error
}
