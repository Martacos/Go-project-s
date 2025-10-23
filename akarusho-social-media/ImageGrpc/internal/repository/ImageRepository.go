package repository

import (
	"context"
	"imagegrpc/internal/model"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ImageRepository interface {
	Create(ctx context.Context, img *model.Image) (primitive.ObjectID, error)
	GetByCode(ctx context.Context, code string) (*model.Image, error)
	Update(ctx context.Context, img *model.Image) error
	Delete(ctx context.Context, code string) error
	FindLastImage(ctx context.Context) (*model.Image, error)
	ListAll(ctx context.Context) ([]*model.Image, error)
}
