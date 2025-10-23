package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Comments struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CommentCode  string             `bson:"commentCode" json:"comment_code"`
	ContentCode  string             `bson:"contentCode" json:"content_code"`
	CommentType  string             `bson:"commentType" json:"comment_type"`
	CommentCount int64              `bson:"commentCount" json:"comment_count"`
	CreatedAt    time.Time          `bson:"createdAt" json:"created_at"`
	UpdatedAt    time.Time          `bson:"updatedAt" json:"updated_at"`
}
