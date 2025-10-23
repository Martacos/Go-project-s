package impl

import (
	"comment/core/model"
	"comment/query/api/repository"
	"errors"

	"gorm.io/gorm"
)

type CommentRepositoryImpl struct {
	DB *gorm.DB
}

func NewCommentRepositoryImpl(db *gorm.DB) repository.CommentRepository {
	return &CommentRepositoryImpl{DB: db}
}

func (r *CommentRepositoryImpl) ExistsByCommentCode(commentCode string) (bool, error) {
	var count int64
	err := r.DB.Model(&model.Comment{}).Where("comment_code =?", commentCode).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *CommentRepositoryImpl) ExistsByContentCode(contentCode string) (bool, error) {
	var count int64
	err := r.DB.Model(&model.Comment{}).Where("content_code = ?", contentCode).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *CommentRepositoryImpl) FindByCommentCode(commentCode string) (*model.Comment, error) {
	var comment model.Comment
	err := r.DB.Where("comment_code = ?", commentCode).First(&comment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &comment, nil
}

func (r *CommentRepositoryImpl) FindByContentCode(contentCode string) (*model.Comment, error) {
	var comment model.Comment
	err := r.DB.Where("content_code = ?", contentCode).First(&comment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &comment, nil
}

func (r *CommentRepositoryImpl) FindLastComment() ([]model.Comment, error) {
	var comments []model.Comment
	err := r.DB.Order("comment_code desc").Find(&comments).Error
	if err != nil {
		return nil, err
	}
	return comments, nil
}
