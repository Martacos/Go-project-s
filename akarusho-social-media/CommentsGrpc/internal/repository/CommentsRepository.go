package repository

import (
	"commentsgrpc/internal/model"
	"context"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CommentsRepository interface {
	Create(ctx context.Context, comment *model.Comments) (primitive.ObjectID, error)
	GetByCommentCode(ctx context.Context, commentCode string) (*model.Comments, error)
	Update(ctx context.Context, comment *model.Comments) error
	Delete(ctx context.Context, commentCode string) error
	ListComments(ctx context.Context) ([]*model.Comments, error)
	IncrementCommentCount(ctx context.Context, commentCode string, increment int64) error
	FindLastComment(ctx context.Context) ([]*model.Comments, error) // méthode attendue
}
