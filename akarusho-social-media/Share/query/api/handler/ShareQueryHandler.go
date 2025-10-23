package handler

import (
	"share/core/model"
	"share/query/api/repository"
	"share/query/api/response"

	"gorm.io/gorm"
)

type ShareQueryHandler struct {
	DB              *gorm.DB
	ShareRepository repository.ShareRepository
}

func NewShareQueryHandler(db *gorm.DB, repo repository.ShareRepository) *ShareQueryHandler {
	return &ShareQueryHandler{
		DB:              db,
		ShareRepository: repo,
	}
}

func (h *ShareQueryHandler) GetShare() ([]response.ShareResponse, error) {
	var shares []model.Share
	if err := h.DB.Find(&shares).Error; err != nil {
		return nil, err
	}

	var shareResponses []response.ShareResponse
	for _, share := range shares {
		shareResponses = append(shareResponses, response.ShareResponse{
			ShareId:     share.ShareId,
			ShareCode:   share.ShareCode,
			ShareType:   share.ShareType,
			ContentCode: share.ContentCode,
			ShareCount:  share.ShareCount,
		})
	}
	return shareResponses, nil
}

func (h *ShareQueryHandler) FindByShareCode(shareCode string) (*response.ShareResponse, error) {
	share, err := h.ShareRepository.FindByShareCode(shareCode)
	if err != nil {
		return nil, err
	}
	if share == nil {
		return nil, nil
	}
	return &response.ShareResponse{
		ShareId:     share.ShareId,
		ShareCode:   share.ShareCode,
		ShareType:   share.ShareType,
		ContentCode: share.ContentCode,
		ShareCount:  share.ShareCount,
	}, nil
}
