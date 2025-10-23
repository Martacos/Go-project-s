package repository

import (
	"context"
	"textgrpc/internal/model"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TextRepository interface {
	Create(ctx context.Context, img *model.Text) (primitive.ObjectID, error)
	GetByCode(ctx context.Context, code string) (*model.Text, error)
	Update(ctx context.Context, img *model.Text) error
	Delete(ctx context.Context, code string) error
	FindLastText(ctx context.Context) (*model.Text, error)
	ListAll(ctx context.Context) ([]*model.Text, error)
}
