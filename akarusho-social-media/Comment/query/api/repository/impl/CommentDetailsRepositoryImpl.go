package impl

import (
	"comment/core/model"
	"comment/query/api/repository"
	"errors"

	"gorm.io/gorm"
)

type CommentDetailsRepositoryImpl struct {
	DB *gorm.DB
}

func NewCommentDetailsRepositoryImpl(db *gorm.DB) repository.CommentDetailsRepository {
	return &CommentDetailsRepositoryImpl{DB: db}
}

func (r *CommentDetailsRepositoryImpl) FindByCommentDetailsCode(commentDetailsCode string) (*model.CommentDetails, error) {
	var commentDetails model.CommentDetails
	err := r.DB.Where("comment_details_code = ?", commentDetailsCode).First(&commentDetails).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &commentDetails, nil
}

func (r *CommentDetailsRepositoryImpl) FindByCommentCodeAndUserCode(commentCode string, userCode string) (*model.CommentDetails, error) {
	var commentDetails model.CommentDetails
	err := r.DB.Where("comment_code = ? AND user_code = ?", commentCode, userCode).First(&commentDetails).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &commentDetails, nil
}

func (r *CommentDetailsRepositoryImpl) FindLastCommentDetails() ([]model.CommentDetails, error) {
	var commentDetails []model.CommentDetails
	err := r.DB.Order("comment_details_code desc").Find(&commentDetails).Error
	if err != nil {
		return nil, err
	}
	return commentDetails, nil
}
