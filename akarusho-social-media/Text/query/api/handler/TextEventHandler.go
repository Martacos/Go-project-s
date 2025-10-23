package handler

import (
	"errors"
	"text/cmd/api/command"
	"text/core/common"
	"text/core/model"
	"text/core/payload"
	repositoryImpl "text/query/api/repository/impl"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TextEventHandler struct {
	DB      *gorm.DB
	Payload payload.TextPayload
}

func NewTextEventHandler(db *gorm.DB, p payload.TextPayload) *TextEventHandler {
	return &TextEventHandler{
		DB:      db,
		Payload: p,
	}
}

func (h *TextEventHandler) RegisterText(cmd command.TextCreatedCommand) (model.Text, error) {
	code, err := h.Payload.GetCode()
	if err != nil {
		return model.Text{}, err
	}

	if err := h.Payload.RegexpTextCode(code); err != nil {
		return model.Text{}, err
	}

	logCreated := common.NewLogCreated()

	text := model.Text{
		TextId:          uuid.New().String(),
		TextCode:        code,
		UserCode:        cmd.UserCode,
		Contenu:         cmd.Contenu,
		LogCreatedAt:    logCreated.At(),
		LogCreatedYear:  logCreated.Year(),
		LogCreatedMouth: logCreated.Month(),
		LogCreatedDay:   logCreated.Date(),
		LogUpdatedAt:    logCreated.Date(),
	}

	if err := h.DB.Create(&text).Error; err != nil {
		return model.Text{}, err
	}

	return text, nil
}

func (h *TextEventHandler) UpdateText(cmd command.TextUpdatedCommand) (model.Text, error) {
	repo := repositoryImpl.NewTextRepositoryImpl(h.DB)
	text, err := repo.FindByTextCode(cmd.TextCode)
	if err != nil {
		return model.Text{}, err
	}

	if text == nil {
		return model.Text{}, errors.New("text is not found")
	}
	logCreated := common.NewLogCreated()

	text.TextCode = cmd.TextCode
	text.UserCode = cmd.UserCode
	text.Contenu = cmd.Contenu
	text.LogUpdatedAt = logCreated.At()

	if err := h.DB.Save(text).Error; err != nil {
		return model.Text{}, err
	}
	return *text, nil
}

func (h *TextEventHandler) DeleteText(textCode string) error {
	repo := repositoryImpl.NewTextRepositoryImpl(h.DB)
	text, err := repo.FindByTextCode(textCode)
	if err != nil {
		return err
	}
	if text == nil {
		return errors.New("Text is not found")
	}

	if err := h.DB.Delete(text).Error; err != nil {
		return err
	}
	return nil
}
