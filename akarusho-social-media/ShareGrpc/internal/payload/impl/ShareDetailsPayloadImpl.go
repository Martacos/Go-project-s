package impl

import (
	"context"
	"sharegrpc/internal/common"
	"sharegrpc/internal/repository"
)

type ShareDetailsPayloadImpl struct {
	shareDetailsRepo repository.ShareDetailsRepository
}

func NewShareDetailsPayloadImpl(shareDetailsRepo repository.ShareDetailsRepository) *ShareDetailsPayloadImpl {
	return &ShareDetailsPayloadImpl{
		shareDetailsRepo: shareDetailsRepo,
	}
}

func (p *ShareDetailsPayloadImpl) GenerateShareDetailsCode(ctx context.Context) (string, error) {
	var code string
	lastShareDetails, err := p.shareDetailsRepo.FindLastSharetDetails(ctx)
	if err != nil {
		return "", err
	}
	if len(lastShareDetails) == 0 {
		code = "SD10000001"
	} else {
		code = lastShareDetails[0].ShareDetailsCode
		code = common.GenerateShareDetailsCode(code)
	}
	return code, nil
}
