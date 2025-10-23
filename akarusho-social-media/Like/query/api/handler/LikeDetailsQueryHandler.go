package handler

import (
	"like/core/model"
	"like/query/api/repository"
	"like/query/api/response"

	"gorm.io/gorm"
)

type LikeDetailsQueryHandler struct {
	DB                    *gorm.DB
	LikeDetailsRepository repository.LikeDetailsRepository
}

func NewLikeDetailsQueryHandler(db *gorm.DB, repo repository.LikeDetailsRepository) *LikeDetailsQueryHandler {
	return &LikeDetailsQueryHandler{
		DB:                    db,
		LikeDetailsRepository: repo,
	}
}

func (h *LikeDetailsQueryHandler) GetLikeDetails() ([]response.LikeDetailsResponse, error) {
	var likeDetails []model.LikeDetails
	if err := h.DB.Find(&likeDetails).Error; err != nil {
		return nil, err
	}

	var likeDetailsResponses []response.LikeDetailsResponse
	for _, likeDetails := range likeDetails {

		likeDetailsResponses = append(likeDetailsResponses, response.LikeDetailsResponse{
			LikeDetailsId:   likeDetails.LikeDetailsId,
			LikeDetailsCode: likeDetails.LikeDetailsCode,
			LikeCode:        likeDetails.LikeCode,
			UserCode:        likeDetails.UserCode,
			LogCreatedAt:    likeDetails.LogCreatedAt,
			LogUpdatedAt:    likeDetails.LogUpdatedAt,
		})
	}
	return likeDetailsResponses, nil
}

func (h *LikeDetailsQueryHandler) FindLikeDetailsByCode(likeDetailsCode string) (*response.LikeDetailsResponse, error) {
	likeDetails, err := h.LikeDetailsRepository.FindByLikeDetailsCode(likeDetailsCode)
	if err != nil {
		return nil, err
	}
	if likeDetails == nil {
		return nil, nil
	}
	responseLikeDetails := &response.LikeDetailsResponse{
		LikeDetailsId:   likeDetails.LikeDetailsId,
		LikeDetailsCode: likeDetails.LikeDetailsCode,
		LikeCode:        likeDetails.LikeCode,
		UserCode:        likeDetails.UserCode,
		LogCreatedAt:    likeDetails.LogCreatedAt,
		LogUpdatedAt:    likeDetails.LogUpdatedAt,
	}
	return responseLikeDetails, nil
}
