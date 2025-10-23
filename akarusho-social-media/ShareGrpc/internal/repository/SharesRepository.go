package repository

import (
	"context"
	"sharegrpc/internal/model"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SharesRepository interface {
	Create(ctx context.Context, share *model.Shares) (primitive.ObjectID, error)
	GetByShareCode(ctx context.Context, shareCode string) (*model.Shares, error)
	Update(ctx context.Context, share *model.Shares) error
	Delete(ctx context.Context, shareCode string) error
	ListShares(ctx context.Context) ([]*model.Shares, error)
	IncrementShareCount(ctx context.Context, shareCode string, increment int64) error
	FindLastShare(ctx context.Context) ([]*model.Shares, error)
}
