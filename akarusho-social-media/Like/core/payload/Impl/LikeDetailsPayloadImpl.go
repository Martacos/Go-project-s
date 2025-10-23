package impl

import (
	"errors"
	"like/core/common"
	"like/query/api/repository"
	"regexp"
)

type LikeDetailsPayloadImpl struct {
	LikeDetailsRepo repository.LikeDetailsRepository
}

func NewLikeDetailsPayloadImpl(likeDetailsRepo repository.LikeDetailsRepository) *LikeDetailsPayloadImpl {
	return &LikeDetailsPayloadImpl{
		LikeDetailsRepo: likeDetailsRepo,
	}
}

func (p *LikeDetailsPayloadImpl) ValidateLikeDetailsCode(likeDetailsCode string) error {
	regexpLikeDetailsCode := `^[A-Za-z0-9]{10}$`
	pattern := regexp.MustCompile(regexpLikeDetailsCode)
	if !pattern.MatchString(likeDetailsCode) {
		return errors.New("Must have ten characters")
	}
	return nil
}

func (p *LikeDetailsPayloadImpl) GenerateLikeDetailsCode() (string, error) {
	var code string
	lastLikeDetails, err := p.LikeDetailsRepo.FindLastLikeDetails()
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
