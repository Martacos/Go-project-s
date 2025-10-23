package repository

import (
	"context"
	"sharegrpc/internal/model"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ShareDetailsRepository interface {
	Create(ctx context.Context, detail *model.ShareDetails) (primitive.ObjectID, error)
	GetByDetailsCode(ctx context.Context, code string) (*model.ShareDetails, error)
	ListByShareCode(ctx context.Context, shareCode string) ([]*model.ShareDetails, error)
	Update(ctx context.Context, detail *model.ShareDetails) error
	Delete(ctx context.Context, detailCode string) error
	FindLastSharetDetails(ctx context.Context) ([]*model.ShareDetails, error) // méthode attendue

}
