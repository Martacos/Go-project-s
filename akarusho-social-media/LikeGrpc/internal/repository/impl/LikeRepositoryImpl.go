package impl

import (
	"context"
	"errors"
	"time"

	"likegrpc/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type LikeRepositoryImpl struct {
	collection *mongo.Collection
}

func NewLikeRepositoryImpl(db *mongo.Database, collectionName string) *LikeRepositoryImpl {
	return &LikeRepositoryImpl{
		collection: db.Collection(collectionName),
	}
}

func (r *LikeRepositoryImpl) Create(ctx context.Context, like *model.Like) (primitive.ObjectID, error) {
	like.CreatedAt = time.Now()
	like.UpdatedAt = time.Now()
	res, err := r.collection.InsertOne(ctx, like)
	if err != nil {
		return primitive.NilObjectID, err
	}
	id, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, mongo.ErrNilDocument
	}
	return id, nil
}

func (r *LikeRepositoryImpl) GetByLikeCode(ctx context.Context, likeCode string) (*model.Like, error) {
	var like model.Like
	filter := bson.M{"likeCode": likeCode}
	err := r.collection.FindOne(ctx, filter).Decode(&like)
	if err != nil {
		return nil, err
	}
	return &like, nil
}

func (r *LikeRepositoryImpl) Update(ctx context.Context, like *model.Like) error {
	filter := bson.M{"likeCode": like.LikeCode}
	like.UpdatedAt = time.Now()
	update := bson.M{"$set": bson.M{
		"contentCode": like.ContentCode,
		"likeType":    like.LikeType,
		"likeCount":   like.LikeCount,
		"updatedAt":   like.UpdatedAt,
	}}
	res, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("aucun document trouvé avec ce likeCode")
	}
	return nil
}

func (r *LikeRepositoryImpl) Delete(ctx context.Context, likeCode string) error {
	filter := bson.M{"likeCode": likeCode}
	res, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return errors.New("aucun document trouvé avec ce likeCode")
	}
	return nil
}

func (r *LikeRepositoryImpl) ListLikes(ctx context.Context) ([]*model.Like, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var likes []*model.Like
	for cursor.Next(ctx) {
		var like model.Like
		if err := cursor.Decode(&like); err != nil {
			return nil, err
		}
		likes = append(likes, &like)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return likes, nil
}

func (r *LikeRepositoryImpl) IncrementLikeCount(ctx context.Context, likeCode string, increment int64) error {
	filter := bson.M{"likeCode": likeCode}
	update := bson.M{
		"$inc": bson.M{"likeCount": increment},
		"$set": bson.M{"updatedAt": time.Now()},
	}
	res, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("aucun document trouvé avec ce likeCode")
	}
	return nil
}

func (r *LikeRepositoryImpl) FindLastLike(ctx context.Context) ([]*model.Like, error) {
	opts := options.FindOne().SetSort(bson.D{{Key: "likeCode", Value: -1}})
	var lastLike model.Like
	err := r.collection.FindOne(ctx, bson.M{}, opts).Decode(&lastLike)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return []*model.Like{}, nil
		}
		return nil, err
	}
	return []*model.Like{&lastLike}, nil
}
