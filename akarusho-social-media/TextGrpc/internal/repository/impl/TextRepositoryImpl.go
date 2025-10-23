package impl

import (
	"context"
	"errors"
	"textgrpc/internal/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type TextRepositoryImpl struct {
	collection *mongo.Collection
}

func NewTextRepositoryImpl(db *mongo.Database, collectionName string) *TextRepositoryImpl {
	return &TextRepositoryImpl{
		collection: db.Collection(collectionName),
	}
}

func (r *TextRepositoryImpl) Create(ctx context.Context, text *model.Text) (primitive.ObjectID, error) {
	text.CreatedAt = time.Now()
	res, err := r.collection.InsertOne(ctx, text)
	if err != nil {
		return primitive.NilObjectID, err
	}
	id, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, mongo.ErrNilDocument
	}
	return id, nil
}

func (r *TextRepositoryImpl) GetByCode(ctx context.Context, code string) (*model.Text, error) {
	var text model.Text
	filter := bson.M{"textCode": code}
	err := r.collection.FindOne(ctx, filter).Decode(&text)
	if err != nil {
		return nil, err
	}
	return &text, nil
}

func (r *TextRepositoryImpl) Update(ctx context.Context, txt *model.Text) error {
	filter := bson.M{"textCode": txt.TextCode}
	update := bson.M{"$set": bson.M{
		"userCode":  txt.UserCode,
		"contenu":   txt.Contenu,
		"updatedAt": time.Now(),
	}}
	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}

func (r *TextRepositoryImpl) Delete(ctx context.Context, code string) error {
	filter := bson.M{"textCode": code}
	_, err := r.collection.DeleteOne(ctx, filter)
	return err
}

func (r *TextRepositoryImpl) FindLastText(ctx context.Context) (*model.Text, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	opts := options.FindOne().SetSort(bson.D{{"textCode", -1}})
	var text model.Text
	err := r.collection.FindOne(ctx, bson.M{}, opts).Decode(&text)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &text, nil
}

func (r *TextRepositoryImpl) ListAll(ctx context.Context) ([]*model.Text, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var texts []*model.Text
	for cursor.Next(ctx) {
		var txt model.Text
		if err := cursor.Decode(&txt); err != nil {
			return nil, err
		}
		texts = append(texts, &txt)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return texts, nil
}
