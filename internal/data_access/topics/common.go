package topics

import (
	"strings"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

// func GetUserFollowingRecord(db *database.Database, topicName string, uid uint) (*models.TopicFollower, error) {

// 	var followingRecord models.TopicFollower
// 	res := db.Where("LOWER(topic_name) = ? AND user_id = ?", strings.ToLower(topicName), uid).First(&followingRecord)
// 	return &followingRecord, res.Error
// }

func GetUserModeratingRecord(db *database.Database, topicName string, uid uint) (*models.TopicModerator, error) {
	var moderatingRecord models.TopicModerator
	res := db.Where("LOWER(topic_name) = ? AND user_id = ?", strings.ToLower(topicName), uid).Preload("Permissions").First(&moderatingRecord)
	return &moderatingRecord, res.Error
}
