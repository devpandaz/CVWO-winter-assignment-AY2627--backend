package topics

import (
	"strings"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
)

func GetByName(db *database.Database, name string, currentUserID uint) (*models.RetrievedTopic, error) {

	// check if current user is banned from this topic
	// var bannedRecord models.TopicBannedUser
	// res := db.Where("LOWER(topic_name) = ? AND user_id = ?", strings.ToLower(name), currentUserID).First(&bannedRecord)
	// if res.Error == nil {
	// 	// banned record found, user is banned from this topic
	// 	return nil, fmt.Errorf("User banned from topic")
	// }

	var requestedTopic models.Topic
	// topicName is case-INsensitive for uniqueness
	res := db.Where("LOWER(name) = ?", strings.ToLower(name)).Preload("Posts").First(&requestedTopic)
	if res.Error != nil {
		return nil, res.Error
	}

	// followedByCurrentUser := false
	// _, err := GetUserFollowingRecord(db, name, currentUserID)
	// if err == nil {
	// 	// found following record, ie current user is following this topic
	// 	followedByCurrentUser = true
	// }

	var moderationsByCurrentUser []models.Permission
	userModeratingRecord, err := GetUserModeratingRecord(db, name, currentUserID)
	if err == nil {
		// current user is moderator of this topic
		moderationsByCurrentUser = userModeratingRecord.Permissions
	}

	// return &models.RetrievedTopic{Topic: &requestedTopic, FollowedByCurrentUser: followedByCurrentUser, ModerationsByCurrentUser: moderationsByCurrentUser}, res.Error
	return &models.RetrievedTopic{Topic: &requestedTopic, ModerationsByCurrentUser: moderationsByCurrentUser}, res.Error
}
