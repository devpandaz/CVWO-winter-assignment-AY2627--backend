package topics

// import (
// 	"fmt"
// 	"strings"

// 	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
// 	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
// )

// func ToggleFollow(db *database.Database, topic *models.RetrievedTopic, uid uint) error {

// 	// check if user is moderator of the topic
// 	// moderators cannot follow a topic, only normal users can
// 	_, err := GetUserModeratingRecord(db, topic.Name, uid)
// 	if err == nil {
// 		// record found, user is moderator, cannot follow topic
// 		return fmt.Errorf("user is moderator, cannot follow topic")
// 	}

// 	followingRecord, err := GetUserFollowingRecord(db, topic.Name, uid)
// 	if err == nil {

// 		// found following record, ie current user is following this topic

// 		res := db.Debug().Delete(&models.TopicFollower{}, "LOWER(topic_name) = ? AND user_id = ?", strings.ToLower(followingRecord.TopicName), followingRecord.UserID) // unfollow
// 		return res.Error

// 	} else {

// 		// not following yet, follow now
// 		res := db.Create(&models.TopicFollower{
// 			TopicName: topic.Name,
// 			UserID:    uid,
// 		})
// 		return res.Error
// 	}
// }
