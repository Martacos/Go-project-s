package impl

import (
	"share/core/common"
	"share/query/api/repository"
)

type SharePayloadImpl struct {
	ShareRepo repository.ShareRepository
}

func NewSharePayloadImpl(shareRepo repository.ShareRepository) *SharePayloadImpl {
	return &SharePayloadImpl{
		ShareRepo: shareRepo,
	}
}

func (p *SharePayloadImpl) GenerateShareCode() (string, error) {
	var code string
	lastShare, err := p.ShareRepo.FindLastShare()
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
