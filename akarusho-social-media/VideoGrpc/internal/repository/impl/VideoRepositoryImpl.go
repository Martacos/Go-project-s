package impl

import (
	"context"
	"errors"
	"time"
	"videogrpc/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type VideoRepositoryImpl struct {
	collection *mongo.Collection
}

func NewVideoRepositoryImpl(db *mongo.Database, collectionName string) *VideoRepositoryImpl {
	return &VideoRepositoryImpl{
		collection: db.Collection(collectionName),
	}
}

func (r *VideoRepositoryImpl) Create(ctx context.Context, vid *model.Video) (primitive.ObjectID, error) {
	vid.CreatedAt = time.Now()
	res, err := r.collection.InsertOne(ctx, vid)
	if err != nil {
		return primitive.NilObjectID, err
	}
	id, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, mongo.ErrNilDocument
	}
	return id, nil
}

func (r *VideoRepositoryImpl) GetByCode(ctx context.Context, code string) (*model.Video, error) {
	var vid model.Video
	filter := bson.M{"videoCode": code}
	err := r.collection.FindOne(ctx, filter).Decode(&vid)
	if err != nil {
		return nil, err
	}
	return &vid, nil
}

func (r *VideoRepositoryImpl) Update(ctx context.Context, vid *model.Video) error {
	filter := bson.M{"videoCode": vid.Code}
	update := bson.M{"$set": bson.M{
		"userCode":     vid.UserCode,
		"pathVideo":    vid.PathVideo,
		"descriptions": vid.Descriptions,
		"sizeVideo":    vid.SizeVideo,
		"updatedAt":    time.Now(),
	}}
	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}

func (r *VideoRepositoryImpl) Delete(ctx context.Context, code string) error {
	filter := bson.M{"videoCode": code}
	_, err := r.collection.DeleteOne(ctx, filter)
	return err
}

func (r *VideoRepositoryImpl) FindLastVideo(ctx context.Context) (*model.Video, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	opts := options.FindOne().SetSort(bson.D{{"videoCode", -1}})
	var vid model.Video
	err := r.collection.FindOne(ctx, bson.M{}, opts).Decode(&vid)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &vid, nil
}

func (r *VideoRepositoryImpl) ListAll(ctx context.Context) ([]*model.Video, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var videos []*model.Video
	for cursor.Next(ctx) {
		var vid model.Video
		if err := cursor.Decode(&vid); err != nil {
			return nil, err
		}
		videos = append(videos, &vid)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return videos, nil
}
