package impl

import (
	"context"
	"videos/internal/common"
	"videos/internal/payload"
	"videos/internal/repository"
)

type VideoPayloadImpl struct {
	VideoRepository repository.VideoRepository
}

func NewVideoPayloadImpl(repo repository.VideoRepository) payload.VideoPayload {
	return &VideoPayloadImpl{
		VideoRepository: repo,
	}
}

func (p *VideoPayloadImpl) GetCode() (string, error) {
	ctx := context.Background()
	lastVideo, err := p.VideoRepository.FindLastVideo(ctx)
	if err != nil {
		return "", err
	}
	var code string
	if lastVideo == nil {
		code = "VI1000001"
	} else {

		code = lastVideo.Code
		code = common.GenerateVideoCode(code)
	}
	return code, nil
}
