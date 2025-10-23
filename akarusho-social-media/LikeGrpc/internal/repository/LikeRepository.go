package repository

import (
	"context"
	"likegrpc/internal/model"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LikeRepository interface {
	Create(ctx context.Context, like *model.Like) (primitive.ObjectID, error)
	GetByLikeCode(ctx context.Context, likeCode string) (*model.Like, error)
	Update(ctx context.Context, like *model.Like) error
	Delete(ctx context.Context, likeCode string) error
	ListLikes(ctx context.Context) ([]*model.Like, error)
	IncrementLikeCount(ctx context.Context, likeCode string, increment int64) error
	FindLastLike(ctx context.Context) ([]*model.Like, error)
}
