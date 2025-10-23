package handler

import (
	"like/core/model"
	"like/query/api/repository"
	"like/query/api/response"

	"gorm.io/gorm"
)

type LikeQueryHandler struct {
	DB             *gorm.DB
	LikeRepository repository.LikeRepository
}

func NewLikeQueryHandler(db *gorm.DB, repo repository.LikeRepository) *LikeQueryHandler {
	return &LikeQueryHandler{
		DB:             db,
		LikeRepository: repo,
	}
}

func (h *LikeQueryHandler) GetLike() ([]response.LikeResponse, error) {
	var likes []model.Like
	if err := h.DB.Find(&likes).Error; err != nil {
		return nil, err
	}

	var likeResponses []response.LikeResponse
	for _, like := range likes {

		likeResponses = append(likeResponses, response.LikeResponse{
			LikeId:      like.LikeId,
			LikeCode:    like.LikeCode,
			LikeType:    like.LikeType,
			ContentCode: like.ContentCode,
			Count:       like.Count,
		})
	}
	return likeResponses, nil
}

func (h *LikeQueryHandler) FindLikeByCode(likeCode string) (*response.LikeResponse, error) {
	like, err := h.LikeRepository.FindByLikeCode(likeCode)
	if err != nil {
		return nil, err
	}
	if like == nil {
		return nil, nil
	}
	responseLike := &response.LikeResponse{
		LikeId:      like.LikeId,
		LikeCode:    like.LikeCode,
		LikeType:    like.LikeType,
		ContentCode: like.ContentCode,
		Count:       like.Count,
	}
	return responseLike, nil
}
