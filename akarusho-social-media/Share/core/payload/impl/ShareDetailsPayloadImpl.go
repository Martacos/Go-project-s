package impl

import (
	"share/core/common"
	"share/query/api/repository"
)

type ShareDetailsPayloadImpl struct {
	ShareDetailsRepo repository.ShareDetailsRepository
}

func NewShareDetailsPayloadImpl(shareDetailsRepo repository.ShareDetailsRepository) *ShareDetailsPayloadImpl {
	return &ShareDetailsPayloadImpl{
		ShareDetailsRepo: shareDetailsRepo,
	}
}

func (p *ShareDetailsPayloadImpl) GenerateShareDetailsCode() (string, error) {
	var code string
	lastShareDetails, err := p.ShareDetailsRepo.FindLastShareDetails()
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
