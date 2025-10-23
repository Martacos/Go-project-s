package impl

import (
	"comment/core/common"
	"comment/query/api/repository"
)

type CommentDetailsPayloadImpl struct {
	commentDetailsRepo repository.CommentDetailsRepository
}

func NewCommentDetailsPayloadImpl(commentDetailsRepo repository.CommentDetailsRepository) *CommentDetailsPayloadImpl {
	return &CommentDetailsPayloadImpl{
		commentDetailsRepo: commentDetailsRepo,
	}
}

func (p *CommentDetailsPayloadImpl) GenerateCommentDetailsCode() (string, error) {
	var code string
	lastCommentDetails, err := p.commentDetailsRepo.FindLastCommentDetails()
	if err != nil {
		return "", err
	}

	if len(lastCommentDetails) == 0 {
		code = "CD10000001"
	} else {
		code = lastCommentDetails[0].CommentDetailsCode
		code = common.GenerateCommentDetailsCode(code)
	}
	return code, nil
}
