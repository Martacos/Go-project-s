package repository

import (
	"commentsgrpc/internal/model"
	"context"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CommentsDetailsRepository interface {
	Create(ctx context.Context, detail *model.CommentsDetails) (primitive.ObjectID, error)
	GetByDetailsCode(ctx context.Context, code string) (*model.CommentsDetails, error)
	ListByCommentCode(ctx context.Context, commentCode string) ([]*model.CommentsDetails, error)
	Update(ctx context.Context, detail *model.CommentsDetails) error
	Delete(ctx context.Context, detailCode string) error
	FindLastCommentDetails(ctx context.Context) ([]*model.CommentsDetails, error) // méthode attendue
}
