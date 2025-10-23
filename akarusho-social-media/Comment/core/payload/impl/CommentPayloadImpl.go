package impl

import (
	"comment/core/common"
	"comment/query/api/repository"
)

type CommentPayloadImpl struct {
	CommentRepo repository.CommentRepository
}

func NewCommentPayloadImpl(commentRepo repository.CommentRepository) *CommentPayloadImpl {
	return &CommentPayloadImpl{
		CommentRepo: commentRepo,
	}
}
func (p *CommentPayloadImpl) GenerateCommentCode() (string, error) {
	var code string
	lastComment, err := p.CommentRepo.FindLastComment()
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
