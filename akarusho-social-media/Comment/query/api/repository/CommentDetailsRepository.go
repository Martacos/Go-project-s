package repository

import "comment/core/model"

type CommentDetailsRepository interface {
	FindByCommentDetailsCode(commentDetailsCode string) (*model.CommentDetails, error)
	FindByCommentCodeAndUserCode(commentCode, userCode string) (*model.CommentDetails, error)
	FindLastCommentDetails() ([]model.CommentDetails, error)
}
