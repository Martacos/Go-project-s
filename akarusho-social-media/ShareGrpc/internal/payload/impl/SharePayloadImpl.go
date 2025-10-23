package impl

import (
	"context"
	"sharegrpc/internal/common"
	"sharegrpc/internal/repository"
)

type SharePayloadImpl struct {
	ShareRepo repository.SharesRepository
}

func NewSharePayloadImpl(shareRepo repository.SharesRepository) *SharePayloadImpl {
	return &SharePayloadImpl{
		ShareRepo: shareRepo,
	}
}

func (p *SharePayloadImpl) GenerateShareCode(ctx context.Context) (string, error) {
	var code string
	lastShare, err := p.ShareRepo.FindLastShare(ctx)
	if err != nil {
		return "", err
	}
	if len(lastShare) == 0 {
		code = "SH10000001"
	} else {
		code = lastShare[0].ShareCode
		code = common.GenerateShareCode(code)
	}
	return code, nil
}
