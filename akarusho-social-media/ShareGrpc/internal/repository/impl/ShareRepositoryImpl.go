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

type SharesRepositoryImpl struct {
	collection *mongo.Collection
}

func NewSharesRepositoryImpl(db *mongo.Database, collectionName string) *SharesRepositoryImpl {
	return &SharesRepositoryImpl{
		collection: db.Collection(collectionName),
	}
}

func (r *SharesRepositoryImpl) Create(ctx context.Context, share *model.Shares) (primitive.ObjectID, error) {
	share.CreatedAt = time.Now()
	share.UpdatedAt = time.Now()
	res, err := r.collection.InsertOne(ctx, share)
	if err != nil {
		return primitive.NilObjectID, err
	}
	id, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, mongo.ErrNilDocument
	}
	return id, nil
}

func (r *SharesRepositoryImpl) GetByShareCode(ctx context.Context, shareCode string) (*model.Shares, error) {
	var share model.Shares
	filter := bson.M{"shareCode": shareCode}
	err := r.collection.FindOne(ctx, filter).Decode(&share)
	if err != nil {
		return nil, err
	}
	return &share, nil
}

func (r *SharesRepositoryImpl) Update(ctx context.Context, share *model.Shares) error {
	filter := bson.M{"shareCode": share.ShareCode}
	share.UpdatedAt = time.Now()
	update := bson.M{"$set": bson.M{
		"contentCode": share.ContentCode,
		"shareType":   share.ShareType,
		"shareCount":  share.ShareCount,
		"updatedAt":   share.UpdatedAt,
	}}
	res, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("aucun document trouvé avec ce shareCode")
	}
	return nil
}

func (r *SharesRepositoryImpl) Delete(ctx context.Context, shareCode string) error {
	filter := bson.M{"shareCode": shareCode}
	res, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return errors.New("aucun document trouvé avec ce shareCode")
	}
	return nil
}

func (r *SharesRepositoryImpl) ListShares(ctx context.Context) ([]*model.Shares, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var shares []*model.Shares
	for cursor.Next(ctx) {
		var share model.Shares
		if err := cursor.Decode(&share); err != nil {
			return nil, err
		}
		shares = append(shares, &share)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return shares, nil
}

func (r *SharesRepositoryImpl) IncrementShareCount(ctx context.Context, shareCode string, increment int64) error {
	filter := bson.M{"shareCode": shareCode}
	update := bson.M{
		"$inc": bson.M{"shareCount": increment},
		"$set": bson.M{"updatedAt": time.Now()},
	}
	res, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("aucun document trouvé avec ce shareCode")
	}
	return nil
}

func (r *SharesRepositoryImpl) FindLastShare(ctx context.Context) ([]*model.Shares, error) {
	opts := options.FindOne().SetSort(bson.D{{Key: "shareCode", Value: -1}})
	var lastShare model.Shares
	err := r.collection.FindOne(ctx, bson.M{}, opts).Decode(&lastShare)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return []*model.Shares{}, nil
		}
		return nil, err
	}
	return []*model.Shares{&lastShare}, nil
}
