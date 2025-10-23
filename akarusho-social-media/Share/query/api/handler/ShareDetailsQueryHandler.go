package handler

import (
	"share/core/model"
	"share/query/api/repository"
	"share/query/api/response"

	"gorm.io/gorm"
)

type ShareDetailsQueryHandler struct {
	DB                     *gorm.DB
	ShareDetailsRepository repository.ShareDetailsRepository
}

func NewShareDetailsQueryHandler(db *gorm.DB, repo repository.ShareDetailsRepository) *ShareDetailsQueryHandler {
	return &ShareDetailsQueryHandler{
		DB:                     db,
		ShareDetailsRepository: repo,
	}
}

func (h *ShareDetailsQueryHandler) GetShareDetails() ([]response.ShareDetailsResponse, error) {
	var details []model.ShareDetails
	if err := h.DB.Find(&details).Error; err != nil {
		return nil, err
	}

	var detailsResponses []response.ShareDetailsResponse
	for _, d := range details {
		detailsResponses = append(detailsResponses, response.ShareDetailsResponse{
			ShareDetailsId:   d.ShareDetailsId,
			ShareDetailsCode: d.ShareDetailsCode,
			ShareCode:        d.ShareCode,
			SendCode:         d.SendCode,
			ReceiveCode:      d.ReceiveCode,
			CreatedAt:        d.CreatedAt,
			UpdatedAt:        d.UpdatedAt,
		})
	}
	return detailsResponses, nil
}

func (h *ShareDetailsQueryHandler) FindByShareDetailsCode(shareDetailsCode string) (*response.ShareDetailsResponse, error) {
	shareDetails, err := h.ShareDetailsRepository.FindByShareDetails(shareDetailsCode)
	if err != nil {
		return nil, err
	}
	if shareDetails == nil {
		return nil, nil
	}
	return &response.ShareDetailsResponse{
		ShareDetailsId:   shareDetails.ShareDetailsId,
		ShareDetailsCode: shareDetails.ShareDetailsCode,
		ShareCode:        shareDetails.ShareCode,
		SendCode:         shareDetails.SendCode,
		ReceiveCode:      shareDetails.ReceiveCode,
		CreatedAt:        shareDetails.CreatedAt,
		UpdatedAt:        shareDetails.UpdatedAt,
	}, nil
}
