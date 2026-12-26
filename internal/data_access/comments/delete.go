package comments

import (
	"fmt"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/database"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/models"
	"gorm.io/gorm"
)

func DeleteComment(db *database.Database, comment *models.RetrievedComment) error {

	// now deleting an INDIVIDUAL comment is a bit special:
	// We want to make it similar to in Reddit:
	// if a comment has replies, the comment only becomes [deleted], as we need to maintain replies hierarchy (ltree)
	// if not, the comment is removed completely and disappears

	// check if comment has any replies left in db
	var reply models.Comment
	res := db.Debug().Where("path <> '' AND subpath(path, -1) = ?", fmt.Sprintf("%d", comment.ID)).First(&reply)
	if res.Error == nil {
		// has replies, set user_id to null and clear comment body only
		res = db.Debug().Exec("UPDATE comments SET user_id = NULL, body = '' WHERE id = ?", comment.ID)
		if res.Error != nil {
			return res.Error
		}
	} else {
		// no replies, delete from db completely
		deleteCommentAndItsAncestorIfAncestorIsDeletedAndHasNoMoreReplies(db, comment.Comment)
	}

	return nil
}

// recursive function to delete a comment from db,
// and also delete its ancestor if the ancestor has no more replies in the db
// example scenario for justification:
// say we have comments:
// a
// - b
// -- c
// then delete b. Bcos b has replies, we make it "[deleted]"
// now it becomes
// a
// - [deleted]
// -- c
// then we delete c. C has no replies, so we delete from db.
// But this will make it become just
// a
// - [deleted]
// so solution is: we remove the [deleted] b from db too, since it has no replies remaining, and it itself is [deleted]
func deleteCommentAndItsAncestorIfAncestorIsDeletedAndHasNoMoreReplies(db *database.Database, comment *models.Comment) error {

	res := db.Delete(comment)
	if res.Error != nil {
		return res.Error
	}

	// find ancestor, if ancestor has no more replies, also delete ancestor from db completely
	var ancestor models.Comment
	res = db.Debug().Where("path = subltree(?, 0, nlevel(?) - 1)", comment.Path, comment.Path).First(&ancestor)
	if res.Error == gorm.ErrRecordNotFound {
		// no ancestor, comment is already top level
	} else {
		// has ancestor

		// check if ancestor has any replies left in db
		var reply models.Comment
		res = db.Debug().Where("path <> '' AND subpath(path, -1) = ?", fmt.Sprintf("%d", ancestor.ID)).First(&reply)
		if res.Error == gorm.ErrRecordNotFound {
			// ancestor no more replies left

			// check if ancestor is also [deleted]
			if ancestor.UserID == nil {
				// ancestor itself is also deleted, and it has no more replies left in db,
				// so delete ancestor from db too
				deleteCommentAndItsAncestorIfAncestorIsDeletedAndHasNoMoreReplies(db, &ancestor)
			}
		} else {
			// ancestor still have replies left, dont do anything
		}
	}

	return nil
}
