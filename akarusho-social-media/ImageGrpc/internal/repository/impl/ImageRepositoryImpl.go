package impl

import (
	"context"
	"errors"
	"imagegrpc/internal/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ImageRepositoryImpl struct {
	collection *mongo.Collection
}

func NewImageRepositoryImpl(db *mongo.Database, collectionName string) *ImageRepositoryImpl {
	return &ImageRepositoryImpl{
		collection: db.Collection(collectionName),
	}
}

func (r *ImageRepositoryImpl) Create(ctx context.Context, img *model.Image) (primitive.ObjectID, error) {
	img.CreatedAt = time.Now()
	res, err := r.collection.InsertOne(ctx, img)
	if err != nil {
		return primitive.NilObjectID, err
	}
	id, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, mongo.ErrNilDocument
	}
	return id, nil
}

func (r *ImageRepositoryImpl) GetByCode(ctx context.Context, code string) (*model.Image, error) {
	var img model.Image
	filter := bson.M{"imageCode": code}
	err := r.collection.FindOne(ctx, filter).Decode(&img)
	if err != nil {
		return nil, err
	}
	return &img, nil
}

func (r *ImageRepositoryImpl) Update(ctx context.Context, img *model.Image) error {
	filter := bson.M{"imageCode": img.Code}
	update := bson.M{"$set": bson.M{
		"userCode":     img.UserCode,
		"pathImage":    img.PathImage,
		"descriptions": img.Descriptions,
		"sizeImage":    img.SizeImage,
		"updatedAt":    time.Now(),
	}}
	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}

func (r *ImageRepositoryImpl) Delete(ctx context.Context, code string) error {
	filter := bson.M{"imageCode": code}
	_, err := r.collection.DeleteOne(ctx, filter)
	return err
}

func (r *ImageRepositoryImpl) FindLastImage(ctx context.Context) (*model.Image, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	opts := options.FindOne().SetSort(bson.D{{"imageCode", -1}})
	var img model.Image
	err := r.collection.FindOne(ctx, bson.M{}, opts).Decode(&img)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &img, nil
}

func (r *ImageRepositoryImpl) ListAll(ctx context.Context) ([]*model.Image, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var images []*model.Image
	for cursor.Next(ctx) {
		var img model.Image
		if err := cursor.Decode(&img); err != nil {
			return nil, err
		}
		images = append(images, &img)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return images, nil
}
