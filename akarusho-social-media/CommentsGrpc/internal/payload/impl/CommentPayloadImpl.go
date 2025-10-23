package impl

import (
	"context"

	"commentsgrpc/internal/common"
	"commentsgrpc/internal/repository"
)

type CommentPayloadImpl struct {
	CommentRepo repository.CommentsRepository
}

func NewCommentPayloadImpl(commentRepo repository.CommentsRepository) *CommentPayloadImpl {
	return &CommentPayloadImpl{
		CommentRepo: commentRepo,
	}
}

func (p *CommentPayloadImpl) GenerateCommentCode(ctx context.Context) (string, error) {
	var code string
	lastComment, err := p.CommentRepo.FindLastComment(ctx)
	if err != nil {
		return "", err
	}
	if len(lastComment) == 0 {
		code = "CM10000001"
	} else {
		code = lastComment[0].CommentCode
		code = common.GenerateCommentCode(code)
	}
	return code, nil
}
