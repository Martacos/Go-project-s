package repository

import (
	"context"
	"videogrpc/internal/model"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type VideoRepository interface {
	Create(ctx context.Context, img *model.Video) (primitive.ObjectID, error)
	GetByCode(ctx context.Context, code string) (*model.Video, error)
	Update(ctx context.Context, img *model.Video) error
	Delete(ctx context.Context, code string) error
	FindLastVideo(ctx context.Context) (*model.Video, error)
	ListAll(ctx context.Context) ([]*model.Video, error)
}
