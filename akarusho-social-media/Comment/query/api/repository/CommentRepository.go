package repository

import "comment/core/model"

type CommentRepository interface {
	ExistsByCommentCode(commentCode string) (bool, error)
	ExistsByContentCode(contentCode string) (bool, error)
	FindByCommentCode(commentCode string) (*model.Comment, error)
	FindByContentCode(contentCode string) (*model.Comment, error)
	FindLastComment() ([]model.Comment, error)
}
