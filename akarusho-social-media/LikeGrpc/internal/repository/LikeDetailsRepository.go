package repository

import (
	"context"
	"likegrpc/internal/model"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LikeDetailsRepository interface {
	Create(ctx context.Context, detail *model.LikeDetails) (primitive.ObjectID, error)
	GetByDetailsCode(ctx context.Context, code string) (*model.LikeDetails, error)
	ListByLikeCode(ctx context.Context, likeCode string) ([]*model.LikeDetails, error)
	Update(ctx context.Context, detail *model.LikeDetails) error
	Delete(ctx context.Context, detailCode string) error
	FindLastLiketDetails(ctx context.Context) ([]*model.LikeDetails, error)
}
