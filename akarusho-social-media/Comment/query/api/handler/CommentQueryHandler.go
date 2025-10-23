package handler

import (
	"comment/core/model"
	"comment/query/api/repository"
	"comment/query/api/response"

	"gorm.io/gorm"
)

type CommentQueryHandler struct {
	DB                *gorm.DB
	CommentRepository repository.CommentRepository
}

func NewCommentQueryHandler(db *gorm.DB, repo repository.CommentRepository) *CommentQueryHandler {
	return &CommentQueryHandler{
		DB:                db,
		CommentRepository: repo,
	}
}

func (h *CommentQueryHandler) GetComment() ([]response.CommentResponse, error) {
	var comments []model.Comment
	if err := h.DB.Find(&comments).Error; err != nil {
		return nil, err
	}

	var commentResponses []response.CommentResponse
	for _, comment := range comments {
		commentResponses = append(commentResponses, response.CommentResponse{
			CommentId:    comment.CommentId,
			CommentCode:  comment.CommentCode,
			ContentCode:  comment.ContentCode,
			CommentType:  comment.CommentType,
			CommentCount: comment.CommentCount,
		})
	}
	return commentResponses, nil
}

func (h *CommentQueryHandler) FindByCommentCode(commentCode string) (*response.CommentResponse, error) {
	comment, err := h.CommentRepository.FindByCommentCode(commentCode)
	if err != nil {
		return nil, err
	}
	if comment == nil {
		return nil, nil
	}
	responseComment := &response.CommentResponse{
		CommentId:    comment.CommentId,
		CommentCode:  comment.CommentCode,
		ContentCode:  comment.ContentCode,
		CommentType:  comment.CommentType,
		CommentCount: comment.CommentCount,
	}
	return responseComment, nil
}
