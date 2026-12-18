package refresh_tokens

import (
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"

	"time"
)

func Rotate(db *database.Database, refreshTokenRecord *models.RefreshToken, newJTI string) error {
	result := db.Model(refreshTokenRecord).Updates(map[string]any{"revoked_at": time.Now(), "replaced_by": newJTI})

	return result.Error
}
