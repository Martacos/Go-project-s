package impl

import (
	"context"

	"commentsgrpc/internal/common"
	"commentsgrpc/internal/repository"
)

type CommentDetailsPayloadImpl struct {
	commentDetailsRepo repository.CommentsDetailsRepository
}

func NewCommentDetailsPayloadImpl(commentDetailsRepo repository.CommentsDetailsRepository) *CommentDetailsPayloadImpl {
	return &CommentDetailsPayloadImpl{
		commentDetailsRepo: commentDetailsRepo,
	}
}

func (p *CommentDetailsPayloadImpl) GenerateCommentDetailsCode(ctx context.Context) (string, error) {
	var code string
	lastCommentDetails, err := p.commentDetailsRepo.FindLastCommentDetails(ctx)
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
