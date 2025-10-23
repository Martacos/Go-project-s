package impl

import (
	"errors"
	"like/core/model"
	"like/query/api/repository"

	"gorm.io/gorm"
)

type LikeDetailsRepositoryImpl struct {
	DB *gorm.DB
}

func NewLikeDetailsRepositoryImpl(db *gorm.DB) repository.LikeDetailsRepository {
	return &LikeDetailsRepositoryImpl{DB: db}
}

func (r *LikeDetailsRepositoryImpl) ExistByUserCode(userCode string) (bool, error) {
	var count int64
	err := r.DB.Model(&model.LikeDetails{}).Where("user_code = ?", userCode).Count(&count).Error
	if err != nil {
		return false, nil
	}
	return count > 0, nil
}

func (r *LikeDetailsRepositoryImpl) ExistByUserCodeAndContentCode(userCode string, contentCode string) (bool, error) {
	var count int64
	err := r.DB.Table("like_details").
		Joins("JOIN likes ON likes.like_code = like_details.like_code").
		Where("like_details.user_code = ? AND likes.content_code = ?", userCode, contentCode).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil

}

func (r *LikeDetailsRepositoryImpl) FindByLikeDetailsCode(likeDetailsCode string) (*model.LikeDetails, error) {
	var likeDetails model.LikeDetails
	err := r.DB.Where("like_details_code = ?", likeDetailsCode).First(&likeDetails).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &likeDetails, nil
}

func (r *LikeDetailsRepositoryImpl) FindLastLikeDetails() ([]model.LikeDetails, error) {
	var details []model.LikeDetails
	err := r.DB.Order("like_details_code desc").Find(&details).Error
	if err != nil {
		return nil, err
	}
	return details, nil
}
