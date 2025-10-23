package impl

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"likegrpc/internal/model"
)

type LikeDetailsRepositoryImpl struct {
	collection *mongo.Collection
}

func NewLikeDetailsRepositoryImpl(db *mongo.Database, collectionName string) *LikeDetailsRepositoryImpl {
	return &LikeDetailsRepositoryImpl{
		collection: db.Collection(collectionName),
	}
}

func (r *LikeDetailsRepositoryImpl) Create(ctx context.Context, detail *model.LikeDetails) (primitive.ObjectID, error) {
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

func (r *LikeDetailsRepositoryImpl) GetByDetailsCode(ctx context.Context, code string) (*model.LikeDetails, error) {
	var detail model.LikeDetails
	filter := bson.M{"likeDetailsCode": code}
	err := r.collection.FindOne(ctx, filter).Decode(&detail)
	if err != nil {
		return nil, err
	}
	return &detail, nil
}

func (r *LikeDetailsRepositoryImpl) ListByLikeCode(ctx context.Context, likeCode string) ([]*model.LikeDetails, error) {
	filter := bson.M{"likeCode": likeCode}
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var details []*model.LikeDetails
	for cursor.Next(ctx) {
		var detail model.LikeDetails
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

func (r *LikeDetailsRepositoryImpl) Update(ctx context.Context, detail *model.LikeDetails) error {
	filter := bson.M{"likeDetailsCode": detail.LikeDetailsCode}
	detail.UpdatedAt = time.Now()
	update := bson.M{"$set": bson.M{
		"userCode":  detail.UserCode,
		"updatedAt": detail.UpdatedAt,
	}}
	res, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("aucun document trouvé avec ce likeDetailsCode")
	}
	return nil
}

func (r *LikeDetailsRepositoryImpl) Delete(ctx context.Context, detailCode string) error {
	filter := bson.M{"likeDetailsCode": detailCode}
	res, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return errors.New("aucun document trouvé avec ce likeDetailsCode")
	}
	return nil
}

func (r *LikeDetailsRepositoryImpl) FindLastLiketDetails(ctx context.Context) ([]*model.LikeDetails, error) {
	opts := options.FindOne().SetSort(bson.D{{Key: "likeDetailsCode", Value: -1}})
	var lastDetail model.LikeDetails
	err := r.collection.FindOne(ctx, bson.M{}, opts).Decode(&lastDetail)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return []*model.LikeDetails{}, nil
		}
		return nil, err
	}
	return []*model.LikeDetails{&lastDetail}, nil
}
