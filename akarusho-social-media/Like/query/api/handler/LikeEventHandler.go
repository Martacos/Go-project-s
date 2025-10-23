package handler

import (
	"errors"
	"like/cmd/api/command"
	"like/core/common"
	"like/core/model"
	"like/core/payload"
	"like/query/api/repository"
	"strconv"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LikeEventHandler struct {
	DB                 *gorm.DB
	LikeRepo           repository.LikeRepository
	LikeDetailsRepo    repository.LikeDetailsRepository
	LikePayload        payload.LikePayload
	LikeDetailsPayload payload.LikeDetailsPayload
}

func NewLikeEventHandler(
	db *gorm.DB,
	likeRepo repository.LikeRepository,
	likeDetailsRepo repository.LikeDetailsRepository,
	likePayload payload.LikePayload,
	likeDetailsPayload payload.LikeDetailsPayload,
) *LikeEventHandler {
	return &LikeEventHandler{
		DB:                 db,
		LikeRepo:           likeRepo,
		LikeDetailsRepo:    likeDetailsRepo,
		LikePayload:        likePayload,
		LikeDetailsPayload: likeDetailsPayload,
	}
}

func (h *LikeEventHandler) Create(cmd command.LikeCreatedCommand) (*model.Like, error) {
	// Vérifier qu'un like pour ce contenu par cet utilisateur n'existe pas déjà.
	// Remarquez que nous passons cmd.ContentCode et non pas cmd.ContentType.
	if err := h.LikePayload.VerifyUniqueLike(cmd.ContentCode, cmd.UserCode); err != nil {
		return nil, err
	}

	like, err := h.LikeRepo.FindByContentCode(cmd.ContentCode)
	if err != nil {
		return nil, err
	}

	if like != nil {
		count, err := strconv.Atoi(like.Count)
		if err != nil {
			return nil, err
		}
		count++
		like.Count = strconv.Itoa(count)
		if err := h.DB.Save(like).Error; err != nil {
			return nil, err
		}
	} else {
		likeCode, err := h.LikePayload.GenerateLikeCode()
		if err != nil {
			return nil, err
		}
		newLike := &model.Like{
			LikeId:      uuid.NewString(),
			LikeCode:    likeCode,
			ContentCode: cmd.ContentCode,
			LikeType:    cmd.ContentType,
			Count:       "1",
		}
		if err := h.DB.Create(newLike).Error; err != nil {
			return nil, err
		}
		like = newLike
	}

	likeDetailsCode, err := h.LikeDetailsPayload.GenerateLikeDetailsCode()
	if err != nil {
		return nil, err
	}
	logCreated := common.NewLogCreated()
	newLikeDetails := &model.LikeDetails{
		LikeDetailsId:   uuid.NewString(),
		LikeDetailsCode: likeDetailsCode,
		LikeCode:        like.LikeCode,
		UserCode:        cmd.UserCode,
		LogCreatedAt:    logCreated.At(),
		LogUpdatedAt:    logCreated.At(),
	}
	if err := h.DB.Create(newLikeDetails).Error; err != nil {
		return nil, err
	}

	return like, nil
}

func (h *LikeEventHandler) Dislike(cmd command.LikeDisLikedCommand) (*model.Like, error) {
	like, err := h.LikeRepo.FindByContentCode(cmd.ContentCode)
	if err != nil {
		return nil, err
	}
	if like == nil {
		return nil, errors.New("like not found for this content")
	}

	var likeDetails model.LikeDetails
	err = h.DB.Where("like_code =? AND user_code = ?", like.LikeCode, cmd.UserCode).First(&likeDetails).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("no like details found for user")
		}
		return nil, err
	}
	if err := h.DB.Delete(&likeDetails).Error; err != nil {
		return nil, err
	}

	currentCount, err := strconv.Atoi(like.Count)
	if err != nil {
		return nil, err
	}

	if currentCount > 1 {
		currentCount--
		like.Count = strconv.Itoa(currentCount)
		if err := h.DB.Save(like).Error; err != nil {
			return nil, err
		}
		return like, nil
	} else {
		if err := h.DB.Delete(like).Error; err != nil {
			return nil, err
		}
		return nil, nil
	}

}
