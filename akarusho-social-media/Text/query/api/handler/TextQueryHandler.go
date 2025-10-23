package handler

import (
	"text/core/model"
	"text/query/api/repository"
	"text/query/api/response"

	"gorm.io/gorm"
)

type TextQueryHandler struct {
	DB             *gorm.DB
	TextRepository repository.TextRepository
}

func NewTextQueryHandler(db *gorm.DB, repo repository.TextRepository) *TextQueryHandler {
	return &TextQueryHandler{
		DB:             db,
		TextRepository: repo,
	}
}

func (h *TextQueryHandler) GetTexts() ([]response.TextResponse, error) {
	var texts []model.Text
	if err := h.DB.Find(&texts).Error; err != nil {
		return nil, err
	}

	var textResponse []response.TextResponse
	for _, text := range texts {
		textResponse = append(textResponse, response.TextResponse{
			TextId:          text.TextId,
			TextCode:        text.TextCode,
			UserCode:        text.UserCode,
			Contenu:         text.Contenu,
			LogCreatedAt:    text.LogCreatedAt,
			LogCreatedYear:  text.LogCreatedYear,
			LogCreatedMouth: text.LogCreatedMouth,
			LogCreatedDay:   text.LogCreatedDay,
			LogUpdatedAt:    text.LogUpdatedAt,
		})
	}
	return textResponse, nil
}

func (h *TextQueryHandler) FindByTextCode(textCode string) (*response.TextResponse, error) {
	text, err := h.TextRepository.FindByTextCode(textCode)
	if err != nil {
		return nil, err
	}
	if text == nil {
		return nil, nil
	}

	responseText := &response.TextResponse{
		TextId:          text.TextId,
		TextCode:        textCode,
		UserCode:        text.UserCode,
		Contenu:         text.Contenu,
		LogCreatedAt:    text.LogCreatedAt,
		LogCreatedYear:  text.LogCreatedYear,
		LogCreatedMouth: text.LogCreatedMouth,
		LogCreatedDay:   text.LogCreatedDay,
		LogUpdatedAt:    text.LogUpdatedAt,
	}
	return responseText, nil
}
