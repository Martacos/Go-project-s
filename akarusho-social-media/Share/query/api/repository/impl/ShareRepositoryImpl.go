package impl

import (
	"errors"
	"share/core/model"
	"share/query/api/repository"

	"gorm.io/gorm"
)

type ShareRepositoryImpl struct {
	DB *gorm.DB
}

func NewShareRepositoryImpl(db *gorm.DB) repository.ShareRepository {
	return &ShareRepositoryImpl{DB: db}
}

func (r *ShareRepositoryImpl) ExistByShareCode(shareCode string) (bool, error) {
	var count int64
	err := r.DB.Model(&model.Share{}).Where("share_code = ?", shareCode).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ShareRepositoryImpl) ExistByContentCode(contentCode string) (bool, error) {
	var count int64
	err := r.DB.Model(&model.Share{}).Where("content_code = ?", contentCode).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ShareRepositoryImpl) FindByShareCode(shareCode string) (*model.Share, error) {
	var share model.Share
	err := r.DB.Where("share_code = ?", shareCode).First(&share).Error
	if err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &share, nil
}

func (r *ShareRepositoryImpl) FindByContentCode(contentCode string) (*model.Share, error) {
	var share model.Share
	err := r.DB.Where("content_code = ?", contentCode).First(&share).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &share, nil
}

func (r *ShareRepositoryImpl) FindLastShare() ([]model.Share, error) {
	var shares []model.Share
	err := r.DB.Order("share_code desc").Find(&shares).Error
	if err != nil {
		return nil, err
	}
	return shares, nil
}
