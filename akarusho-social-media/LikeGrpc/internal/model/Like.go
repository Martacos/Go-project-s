package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Like struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	LikeCode    string             `bson:"likeCode" json:"like_code"`
	ContentCode string             `bson:"contentCode" json:"content_code"`
	LikeType    string             `bson:"likeType" json:"like_type"`
	LikeCount   int64              `bson:"likeCount" json:"like_count"`
	CreatedAt   time.Time          `bson:"createdAt" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updatedAt" json:"updated_at"`
}
