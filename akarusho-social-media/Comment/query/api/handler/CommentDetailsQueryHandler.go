package handler

import (
	"comment/core/model"
	"comment/query/api/repository"
	"comment/query/api/response"

	"gorm.io/gorm"
)

type CommentDetailsQueryHandler struct {
	DB                       *gorm.DB
	CommentDetailsRepository repository.CommentDetailsRepository
}

func NewCommentDetailsQueryHandler(db *gorm.DB, repo repository.CommentDetailsRepository) *CommentDetailsQueryHandler {
	return &CommentDetailsQueryHandler{
		DB:                       db,
		CommentDetailsRepository: repo,
	}
}

func (h *CommentDetailsQueryHandler) GetCommentDetails() ([]response.CommentDetailsResponse, error) {
	var commentDetails []model.CommentDetails
	if err := h.DB.Find(&commentDetails).Error; err != nil {
		return nil, err
	}

	var commentDetailsResponse []response.CommentDetailsResponse
	for _, commentDetails := range commentDetails {
		commentDetailsResponse = append(commentDetailsResponse, response.CommentDetailsResponse{
			CommentDetailsId:   commentDetails.CommentDetailsId,
			CommentDetailsCode: commentDetails.CommentDetailsCode,
			CommentCode:        commentDetails.CommentCode,
			UserCode:           commentDetails.UserCode,
			CreatedAt:          commentDetails.CreatedAt,
			UpdatedAt:          commentDetails.UpdatedAt,
		})

	}
	return commentDetailsResponse, nil
}

func (h *CommentDetailsQueryHandler) GetCommentDetailsByCode(commentDetailsCode string) (*response.CommentDetailsResponse, error) {
	commentDetails, err := h.CommentDetailsRepository.FindByCommentDetailsCode(commentDetailsCode)
	if err != nil {
		return nil, err
	}
	if commentDetails == nil {
		return nil, nil
	}
	responseCommentDetails := &response.CommentDetailsResponse{
		CommentDetailsId:   commentDetails.CommentDetailsId,
		CommentDetailsCode: commentDetails.CommentDetailsCode,
		CommentCode:        commentDetails.CommentCode,
		UserCode:           commentDetails.UserCode,
		CreatedAt:          commentDetails.CreatedAt,
		UpdatedAt:          commentDetails.UpdatedAt,
	}
	return responseCommentDetails, nil
}
