package impl

import (
	"context"
	"errors"
	"time"

	"commentsgrpc/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CommentsDetailsRepositoryImpl struct {
	collection *mongo.Collection
}

func NewCommentsDetailsRepositoryImpl(db *mongo.Database, collectionName string) *CommentsDetailsRepositoryImpl {
	return &CommentsDetailsRepositoryImpl{
		collection: db.Collection(collectionName),
	}
}

func (r *CommentsDetailsRepositoryImpl) Create(ctx context.Context, detail *model.CommentsDetails) (primitive.ObjectID, error) {
	detail.CreatedAt = time.Now()
	detail.UpdatedAt = time.Now()
	res, err := r.collection.InsertOne(ctx, detail)
	if err != nil {
		return primitive.NilObjectID, err
	}
	id, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, mongo.ErrNilDocument
	}
	return id, nil
}

func (r *CommentsDetailsRepositoryImpl) GetByDetailsCode(ctx context.Context, code string) (*model.CommentsDetails, error) {
	var detail model.CommentsDetails
	filter := bson.M{"commentDetailsCode": code}
	err := r.collection.FindOne(ctx, filter).Decode(&detail)
	if err != nil {
		return nil, err
	}
	return &detail, nil
}

func (r *CommentsDetailsRepositoryImpl) ListByCommentCode(ctx context.Context, commentCode string) ([]*model.CommentsDetails, error) {
	filter := bson.M{"commentCode": commentCode}
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var details []*model.CommentsDetails
	for cursor.Next(ctx) {
		var detail model.CommentsDetails
		if err := cursor.Decode(&detail); err != nil {
			return nil, err
		}
		details = append(details, &detail)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return details, nil
}

func (r *CommentsDetailsRepositoryImpl) Update(ctx context.Context, detail *model.CommentsDetails) error {
	filter := bson.M{"commentDetailsCode": detail.CommentDetailsCode}
	detail.UpdatedAt = time.Now()
	update := bson.M{"$set": bson.M{
		"comment":   detail.Comment,
		"updatedAt": detail.UpdatedAt,
	}}
	res, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("aucun document trouvé avec ce commentDetailsCode")
	}
	return nil
}

func (r *CommentsDetailsRepositoryImpl) Delete(ctx context.Context, detailCode string) error {
	filter := bson.M{"commentDetailsCode": detailCode}
	res, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return errors.New("aucun document trouvé avec ce commentDetailsCode")
	}
	return nil
}

// FindLastCommentDetails retourne le dernier document CommentsDetails basé sur "commentDetailsCode".
func (r *CommentsDetailsRepositoryImpl) FindLastCommentDetails(ctx context.Context) ([]*model.CommentsDetails, error) {
	opts := options.FindOne().SetSort(bson.D{{Key: "commentDetailsCode", Value: -1}})
	var lastDetail model.CommentsDetails
	err := r.collection.FindOne(ctx, bson.M{}, opts).Decode(&lastDetail)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return []*model.CommentsDetails{}, nil
		}
		return nil, err
	}
	return []*model.CommentsDetails{&lastDetail}, nil
}
