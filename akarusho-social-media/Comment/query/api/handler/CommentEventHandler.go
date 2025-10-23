package handler

import (
	"comment/cmd/api/command"
	"comment/core/common"
	"comment/core/model"
	"comment/core/payload"
	"comment/query/api/repository"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func NewCommentEventHandler(
	db *gorm.DB,
	commentRepo repository.CommentRepository,
	commentDetailsRepo repository.CommentDetailsRepository,
	commentPayload payload.CommentPayload,
	commentDetailsPayload payload.CommentDetailsPayload,
) *CommentEventHandler {
	return &CommentEventHandler{
		DB:                    db,
		CommentRepo:           commentRepo,
		CommentDetailsRepo:    commentDetailsRepo,
		CommentPayload:        commentPayload,
		CommentDetailsPayload: commentDetailsPayload,
	}
}

type CommentEventHandler struct {
	DB                    *gorm.DB
	CommentRepo           repository.CommentRepository
	CommentDetailsRepo    repository.CommentDetailsRepository
	CommentPayload        payload.CommentPayload
	CommentDetailsPayload payload.CommentDetailsPayload
}

func (h *CommentEventHandler) Create(cmd command.CommentCreatedCommand) (*model.Comment, error) {

	comment, err := h.CommentRepo.FindByContentCode(cmd.ContentCode)
	if err != nil {
		return nil, err
	}

	if comment != nil {
		comment.CommentCount++
		if err := h.DB.Save(comment).Error; err != nil {
			return nil, err
		}

		commentDetailsCode, err := h.CommentDetailsPayload.GenerateCommentDetailsCode()
		if err != nil {
			return nil, err
		}
		newCommentDetails := &model.CommentDetails{
			CommentDetailsId:   uuid.NewString(),
			CommentDetailsCode: commentDetailsCode,
			CommentCode:        comment.CommentCode,
			UserCode:           cmd.UserCode,
			Comment:            cmd.Comment,
			CreatedAt:          common.NewLogCreated().Date(),
			UpdatedAt:          common.NewLogCreated().Date(),
		}
		if err := h.DB.Create(newCommentDetails).Error; err != nil {
			return nil, err
		}
		return comment, nil
	}

	commentCode, err := h.CommentPayload.GenerateCommentCode()
	if err != nil {
		return nil, err
	}
	newComment := &model.Comment{
		CommentId:    uuid.NewString(),
		CommentCode:  commentCode,
		ContentCode:  cmd.ContentCode,
		CommentType:  cmd.CommentType,
		CommentCount: 1,
	}
	if err := h.DB.Create(newComment).Error; err != nil {
		return nil, err
	}

	commentDetailsCode, err := h.CommentDetailsPayload.GenerateCommentDetailsCode()
	if err != nil {
		return nil, err
	}
	newCommentDetails := &model.CommentDetails{
		CommentDetailsId:   uuid.NewString(),
		CommentDetailsCode: commentDetailsCode,
		CommentCode:        newComment.CommentCode,
		UserCode:           cmd.UserCode,
		Comment:            cmd.Comment,
		CreatedAt:          common.NewLogCreated().Date(),
		UpdatedAt:          common.NewLogCreated().Date(),
	}
	if err := h.DB.Create(newCommentDetails).Error; err != nil {
		return nil, err
	}

	return newComment, nil
}

func (h *CommentEventHandler) Update(cmd command.CommentUpdatedCommand) (*model.Comment, *model.CommentDetails, error) {
	comment, err := h.CommentRepo.FindByCommentCode(cmd.CommentCode)
	if err != nil {
		return nil, nil, err
	}
	if comment == nil {
		return nil, nil, fmt.Errorf("comment not found")
	}

	commentDetails, err := h.CommentDetailsRepo.FindByCommentCodeAndUserCode(cmd.CommentCode, cmd.UserCode)
	if err != nil {
		return nil, nil, err
	}
	if commentDetails == nil {
		return nil, nil, fmt.Errorf("comment details not found")
	}

	comment.CommentType = cmd.CommentType
	commentDetails.Comment = cmd.Comment
	commentDetails.UpdatedAt = common.NewLogCreated().Date()

	if err := h.DB.Save(comment).Error; err != nil {
		return nil, nil, err
	}
	if err := h.DB.Save(commentDetails).Error; err != nil {
		return nil, nil, err
	}

	return comment, commentDetails, nil
}

func (h *CommentEventHandler) Delete(commentDetailsCode string) error {

	commentDetails, err := h.CommentDetailsRepo.FindByCommentDetailsCode(commentDetailsCode)
	if err != nil {
		return err
	}
	if commentDetails == nil {
		return fmt.Errorf("comment details not found")
	}

	comment, err := h.CommentRepo.FindByCommentCode(commentDetails.CommentCode)
	if err != nil {
		return err
	}
	if comment == nil {
		return fmt.Errorf("comment not found")
	}

	if err := h.DB.Where("comment_details_code = ?", commentDetailsCode).Delete(&model.CommentDetails{}).Error; err != nil {
		return err
	}

	if comment.CommentCount > 1 {
		comment.CommentCount--
		if err := h.DB.Save(comment).Error; err != nil {
			return err
		}
	} else {
		if err := h.DB.Delete(comment).Error; err != nil {
			return err
		}
	}

	return nil
}
