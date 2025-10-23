package impl

import (
	"context"
	"textgrpc/internal/common"
	"textgrpc/internal/payload"
	"textgrpc/internal/repository"
)

type TextPayloadImpl struct {
	TextRepository repository.TextRepository
}

func NewTextPayloadImpl(repo repository.TextRepository) payload.TextPayload {
	return &TextPayloadImpl{
		TextRepository: repo,
	}
}

func (p *TextPayloadImpl) GetCode() (string, error) {
	ctx := context.Background()
	lastImage, err := p.TextRepository.FindLastText(ctx)
	if err != nil {
		return "", err
	}
	var code string
	if lastImage == nil {
		code = "TX1000001"
	} else {

		code = lastImage.TextCode
		code = common.GenerateTextCode(code)
	}
	return code, nil
}
