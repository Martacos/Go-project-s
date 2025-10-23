package impl

import (
	"context"
	"likegrpc/internal/common"
	"likegrpc/internal/repository"
)

type LikeDetailsPayloadImpl struct {
	likeDetailsRepo repository.LikeDetailsRepository
}

func NewLikeDetailsPayloadImpl(likeDetailsRepo repository.LikeDetailsRepository) *LikeDetailsPayloadImpl {
	return &LikeDetailsPayloadImpl{
		likeDetailsRepo: likeDetailsRepo,
	}
}

func (p *LikeDetailsPayloadImpl) GenerateShareDetailsCode(ctx context.Context) (string, error) {
	var code string
	lastLikeDetails, err := p.likeDetailsRepo.FindLastLiketDetails(ctx)
	if err != nil {
		return "", err
	}
	if len(lastLikeDetails) == 0 {
		code = "LD10000001"
	} else {
		code = lastLikeDetails[0].LikeDetailsCode
		code = common.GenerateLikeDetailsCode(code)
	}
	return code, nil
}
