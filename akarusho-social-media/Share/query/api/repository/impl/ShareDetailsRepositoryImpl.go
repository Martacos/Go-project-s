package impl

import (
	"errors"
	"share/core/model"
	"share/query/api/repository"

	"gorm.io/gorm"
)

type ShareDetailsRepositoryImpl struct {
	DB *gorm.DB
}

func NewShareDetailsRepositoryImpl(db *gorm.DB) repository.ShareDetailsRepository {
	return &ShareDetailsRepositoryImpl{DB: db}
}

func (r *ShareDetailsRepositoryImpl) ExistsByShareDetails(shareDetailsCode string) (bool, error) {
	var count int64
	err := r.DB.Model(&model.ShareDetails{}).Where("share_details_code", shareDetailsCode).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ShareDetailsRepositoryImpl) FindByShareDetails(shareDetailsCode string) (*model.ShareDetails, error) {
	var shareDetails model.ShareDetails
	err := r.DB.Where("share_details_code", shareDetailsCode).First(&shareDetails).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &shareDetails, nil
}

func (r *ShareDetailsRepositoryImpl) FindLastShareDetails() ([]model.ShareDetails, error) {
	var shareDetails []model.ShareDetails
	err := r.DB.Order("share_details_code desc").Find(&shareDetails).Error
	if err != nil {
		return nil, err
	}
	return shareDetails, nil

}
