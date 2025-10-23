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

type CommentsRepositoryImpl struct {
	collection *mongo.Collection
}

func NewCommentsRepositoryImpl(db *mongo.Database, collectionName string) *CommentsRepositoryImpl {
	return &CommentsRepositoryImpl{
		collection: db.Collection(collectionName),
	}
}

func (r *CommentsRepositoryImpl) Create(ctx context.Context, comment *model.Comments) (primitive.ObjectID, error) {
	comment.CreatedAt = time.Now()
	comment.UpdatedAt = time.Now()
	res, err := r.collection.InsertOne(ctx, comment)
	if err != nil {
		return primitive.NilObjectID, err
	}
	id, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, mongo.ErrNilDocument
	}
	return id, nil
}

func (r *CommentsRepositoryImpl) GetByCommentCode(ctx context.Context, commentCode string) (*model.Comments, error) {
	var comment model.Comments
	filter := bson.M{"commentCode": commentCode}
	err := r.collection.FindOne(ctx, filter).Decode(&comment)
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

func (r *CommentsRepositoryImpl) Update(ctx context.Context, comment *model.Comments) error {
	filter := bson.M{"commentCode": comment.CommentCode}
	comment.UpdatedAt = time.Now()
	update := bson.M{"$set": bson.M{
		"contentCode":  comment.ContentCode,
		"commentType":  comment.CommentType,
		"commentCount": comment.CommentCount,
		"updatedAt":    comment.UpdatedAt,
	}}
	res, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("aucun document trouvé avec ce commentCode")
	}
	return nil
}

func (r *CommentsRepositoryImpl) Delete(ctx context.Context, commentCode string) error {
	filter := bson.M{"commentCode": commentCode}
	res, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return errors.New("aucun document trouvé avec ce commentCode")
	}
	return nil
}

func (r *CommentsRepositoryImpl) IncrementCommentCount(ctx context.Context, commentCode string, increment int64) error {
	filter := bson.M{"commentCode": commentCode}
	update := bson.M{
		"$inc": bson.M{"commentCount": increment},
		"$set": bson.M{"updatedAt": time.Now()},
	}
	res, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errors.New("aucun document trouvé avec ce commentCode")
	}
	return nil
}

func (r *CommentsRepositoryImpl) ListComments(ctx context.Context) ([]*model.Comments, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var comments []*model.Comments
	for cursor.Next(ctx) {
		var comment model.Comments
		if err := cursor.Decode(&comment); err != nil {
			return nil, err
		}
		comments = append(comments, &comment)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return comments, nil
}

// FindLastComment retourne le dernier document Comments basé sur le champ "commentCode" en tri décroissant.
func (r *CommentsRepositoryImpl) FindLastComment(ctx context.Context) ([]*model.Comments, error) {
	opts := options.FindOne().SetSort(bson.D{{Key: "commentCode", Value: -1}})
	var lastComment model.Comments
	err := r.collection.FindOne(ctx, bson.M{}, opts).Decode(&lastComment)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return []*model.Comments{}, nil
		}
		return nil, err
	}
	return []*model.Comments{&lastComment}, nil
}
