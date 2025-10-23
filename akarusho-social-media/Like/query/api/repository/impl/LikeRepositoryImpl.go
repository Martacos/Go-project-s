package impl

import (
	"errors"
	"like/core/model"
	"like/query/api/repository"

	"gorm.io/gorm"
)

type LikeRepositoryImpl struct {
	DB *gorm.DB
}

func NewLikeRepositoryImpl(db *gorm.DB) repository.LikeRepository {
	return &LikeRepositoryImpl{DB: db}
}

func (r *LikeRepositoryImpl) ExistsByLikeCode(likeCode string) (bool, error) {
	var count int64
	err := r.DB.Model(&model.Like{}).Where("like_code = ?", likeCode).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *LikeRepositoryImpl) ExistsByContentCode(contentCode string) (bool, error) {
	var count int64
	err := r.DB.Model(&model.Like{}).Where("content_code = ?", contentCode).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *LikeRepositoryImpl) FindByLikeCode(likeCode string) (*model.Like, error) {
	var like model.Like
	err := r.DB.Where("like_code = ?", likeCode).First(&like).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &like, nil
}

func (r *LikeRepositoryImpl) FindByContentCode(contentCode string) (*model.Like, error) {
	var like model.Like
	err := r.DB.Where("content_code = ?", contentCode).First(&like).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &like, nil
}

func (r *LikeRepositoryImpl) FindLastLike() ([]model.Like, error) {
	var likes []model.Like
	err := r.DB.Order("like_code desc").Find(&likes).Error
	if err != nil {
		return nil, err
	}
	return likes, nil
}
