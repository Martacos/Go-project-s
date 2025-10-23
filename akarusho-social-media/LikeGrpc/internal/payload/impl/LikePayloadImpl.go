package impl

import (
	"context"
	"likegrpc/internal/common"
	"likegrpc/internal/repository"
)

type LikePayloadImpl struct {
	LikeRepo repository.LikeRepository
}

func NewLikePayloadImpl(likeRepo repository.LikeRepository) *LikePayloadImpl {
	return &LikePayloadImpl{
		LikeRepo: likeRepo,
	}
}

func (p *LikePayloadImpl) GenerateLikeCode(ctx context.Context) (string, error) {
	var code string
	lastLike, err := p.LikeRepo.FindLastLike(ctx)
	if err != nil {
		return "", err
	}
	if len(lastLike) == 0 {
		code = "LK10000001"
	} else {
		code = lastLike[0].LikeCode
		code = common.GenerateLikeCode(code)
	}
	return code, nil
}
