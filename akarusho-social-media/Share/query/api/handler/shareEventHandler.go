package handler

import (
	"fmt"
	"strconv"

	"share/cmd/api/command"
	"share/core/common"
	"share/core/model"
	"share/core/payload"
	"share/query/api/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func NewShareEventHandler(
	db *gorm.DB,
	shareRepo repository.ShareRepository,
	shareDetailsRepo repository.ShareDetailsRepository,
	sharePayload payload.SharePayload,
	shareDetailsPayload payload.ShareDetailsPayload,
) *ShareEventHandler {
	return &ShareEventHandler{
		DB:                  db,
		ShareRepo:           shareRepo,
		ShareDetailsRepo:    shareDetailsRepo,
		SharePayload:        sharePayload,
		ShareDetailsPayload: shareDetailsPayload,
	}
}

type ShareEventHandler struct {
	DB                  *gorm.DB
	ShareRepo           repository.ShareRepository
	ShareDetailsRepo    repository.ShareDetailsRepository
	SharePayload        payload.SharePayload
	ShareDetailsPayload payload.ShareDetailsPayload
}

func (h *ShareEventHandler) Create(cmd command.ShareCreatedCommand) (*model.Share, error) {

	if err := cmd.Validate(); err != nil {
		return nil, err
	}

	share, err := h.ShareRepo.FindByContentCode(cmd.ContentCode)
	if err != nil {
		return nil, err
	}

	if share != nil {
		currentCount, convErr := strconv.Atoi(share.ShareCount)
		if convErr != nil {
			return nil, fmt.Errorf("erreur de conversion du ShareCount: %v", convErr)
		}

		currentCount++
		share.ShareCount = strconv.Itoa(currentCount)

		if err := h.DB.Save(share).Error; err != nil {
			return nil, err
		}

		shareDetailsCode, err := h.ShareDetailsPayload.GenerateShareDetailsCode()
		if err != nil {
			return nil, err
		}

		newShareDetails := &model.ShareDetails{
			ShareDetailsId:   uuid.NewString(),
			ShareDetailsCode: shareDetailsCode,
			ShareCode:        share.ShareCode,
			SendCode:         cmd.SendCode,
			ReceiveCode:      cmd.ReceiveCode,
			CreatedAt:        common.NewLogCreated().Date(),
			UpdatedAt:        common.NewLogCreated().Date(),
		}

		if err := h.DB.Create(newShareDetails).Error; err != nil {
			return nil, err
		}

		return share, nil
	}

	shareCode, err := h.SharePayload.GenerateShareCode()
	if err != nil {
		return nil, err
	}

	newShare := &model.Share{
		ShareId:     uuid.NewString(),
		ShareCode:   shareCode,
		ShareType:   cmd.ShareType,
		ContentCode: cmd.ContentCode,
		ShareCount:  "1",
	}

	if err := h.DB.Create(newShare).Error; err != nil {
		return nil, err
	}

	shareDetailsCode, err := h.ShareDetailsPayload.GenerateShareDetailsCode()
	if err != nil {
		return nil, err
	}

	newShareDetails := &model.ShareDetails{
		ShareDetailsId:   uuid.NewString(),
		ShareDetailsCode: shareDetailsCode,
		ShareCode:        newShare.ShareCode,
		SendCode:         cmd.SendCode,
		ReceiveCode:      cmd.ReceiveCode,
		CreatedAt:        common.NewLogCreated().Date(),
		UpdatedAt:        common.NewLogCreated().Date(),
	}

	if err := h.DB.Create(newShareDetails).Error; err != nil {
		return nil, err
	}

	return newShare, nil
}
