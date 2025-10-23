package impl

import (
	"context"
	"errors"
	"time"

	"sharegrpc/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ShareDetailsRepositoryImpl struct {
	collection *mongo.Collection
}

func NewShareDetailsRepositoryImpl(db *mongo.Database, collectionName string) *ShareDetailsRepositoryImpl {
	return &ShareDetailsRepositoryImpl{
		collection: db.Collection(collectionName),
	}
}

func (r *ShareDetailsRepositoryImpl) Create(ctx context.Context, detail *model.ShareDetails) (primitive.ObjectID, error) {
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

func (r *ShareDetailsRepositoryImpl) GetByDetailsCode(ctx context.Context, code string) (*model.ShareDetails, error) {
	var detail model.ShareDetails
	filter := bson.M{"shareDetailsCode": code}
	err := r.collection.FindOne(ctx, filter).Decode(&detail)
	if err != nil {
		return nil, err
	}
	return &detail, nil
}

func (r *ShareDetailsRepositoryImpl) ListByShareCode(ctx context.Context, shareCode string) ([]*model.ShareDetails, error) {
	filter := bson.M{"shareCode": shareCode}
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var details []*model.ShareDetails
	for cursor.Next(ctx) {
		var detail model.ShareDetails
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

func (r *ShareDetailsRepositoryImpl) Update(ctx context.Context, detail *model.ShareDetails) error {
	filter := bson.M{"shareDetailsCode": detail.ShareDetailsCode}
	detail.UpdatedAt = time.Now()
	update := bson.M{"$set": bson.M{
		"sendCode":    detail.SendCode,
		"receiveCode": detail.ReceiveCode,
		"updatedAt":   detail.UpdatedAt,
	}}
	res, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("aucun document trouvé avec ce shareDetailsCode")
	}
	return nil
}

func (r *ShareDetailsRepositoryImpl) Delete(ctx context.Context, detailCode string) error {
	filter := bson.M{"shareDetailsCode": detailCode}
	res, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return errors.New("aucun document trouvé avec ce shareDetailsCode")
	}
	return nil
}

func (r *ShareDetailsRepositoryImpl) FindLastSharetDetails(ctx context.Context) ([]*model.ShareDetails, error) {
	opts := options.FindOne().SetSort(bson.D{{Key: "shareDetailsCode", Value: -1}})
	var lastDetail model.ShareDetails
	err := r.collection.FindOne(ctx, bson.M{}, opts).Decode(&lastDetail)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return []*model.ShareDetails{}, nil
		}
		return nil, err
	}
	return []*model.ShareDetails{&lastDetail}, nil
}
