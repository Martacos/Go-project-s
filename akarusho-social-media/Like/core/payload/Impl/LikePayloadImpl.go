package impl

import (
	"errors"
	"like/core/common"
	"like/query/api/repository"
	"regexp"
)

type LikePayloadImpl struct {
	LikeRepo        repository.LikeRepository
	LikeDetailsRepo repository.LikeDetailsRepository
}

func NewLikePayloadImpl(likeRepo repository.LikeRepository, likeDetailsRepo repository.LikeDetailsRepository) *LikePayloadImpl {
	return &LikePayloadImpl{
		LikeRepo:        likeRepo,
		LikeDetailsRepo: likeDetailsRepo,
	}
}

func (p *LikePayloadImpl) ValidateLikeCode(likeCode string) error {
	regexpLikeCode := `^[A-Za-z0-9]{10}$`
	pattern := regexp.MustCompile(regexpLikeCode)
	if !pattern.MatchString(likeCode) {
		return errors.New("Must have ten characters")
	}
	return nil
}

func (p *LikePayloadImpl) VerifyUniqueLike(contentCode string, userCode string) error {
	exists, err := p.LikeRepo.ExistsByContentCode(contentCode)
	if err != nil {
		return err
	}
	if exists {
		liked, err := p.LikeDetailsRepo.ExistByUserCodeAndContentCode(userCode, contentCode)
		if err != nil {
			return err
		}
		if liked {
			return errors.New("The user has already liked this post.")
		}
	}
	return nil
}

func (p *LikePayloadImpl) GenerateLikeCode() (string, error) {
	var code string
	lastLikes, err := p.LikeRepo.FindLastLike()
	if err != nil {
		return "", err
	}

	if len(lastLikes) == 0 {
		code = "LK10000001"
	} else {
		code = lastLikes[0].LikeCode
		code = common.GenerateLikeCode(code)
	}
	return code, nil
}
