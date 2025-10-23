package impl

import (
	"context"
	"imagegrpc/internal/common"
	"imagegrpc/internal/payload"
	"imagegrpc/internal/repository"
)

type ImagePayloadImpl struct {
	ImageRepository repository.ImageRepository
}

func NewImagePayloadImpl(repo repository.ImageRepository) payload.ImagePayload {
	return &ImagePayloadImpl{
		ImageRepository: repo,
	}
}

func (p *ImagePayloadImpl) GetCode() (string, error) {
	ctx := context.Background()
	lastImage, err := p.ImageRepository.FindLastImage(ctx)
	if err != nil {
		return "", err
	}
	var code string
	if lastImage == nil {
		code = "IM10000001"
	} else {

		code = lastImage.Code
		code = common.GenerateImageCode(code)
	}
	return code, nil
}
