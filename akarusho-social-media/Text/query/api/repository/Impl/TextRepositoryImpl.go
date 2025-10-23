package impl

import (
	"errors"
	"text/core/model"
	"text/query/api/repository"

	"gorm.io/gorm"
)

type TextRepositoryImpl struct {
	DB *gorm.DB
}

func NewTextRepositoryImpl(db *gorm.DB) repository.TextRepository {
	return &TextRepositoryImpl{DB: db}
}

func (r *TextRepositoryImpl) FindLastText() (*model.Text, error) {
	var text model.Text
	err := r.DB.Order("text_code desc").First(&text).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &text, nil
}

func (r *TextRepositoryImpl) FindByTextCode(textCode string) (*model.Text, error) {
	var text model.Text
	err := r.DB.Where("text_code = ?", textCode).First(&text).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &text, nil
}
