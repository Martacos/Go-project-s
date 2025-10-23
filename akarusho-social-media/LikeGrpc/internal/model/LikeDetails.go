package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LikeDetails struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	LikeDetailsCode string             `bson:"likeDetailsCode" json:"like_details_code"`
	LikeCode        string             `bson:"likeCode" json:"like_code"`
	UserCode        string             `bson:"userCode" json:"user_code"`
	CreatedAt       time.Time          `bson:"createdAt" json:"created_at"`
	UpdatedAt       time.Time          `bson:"updatedAt" json:"updated_at"`
}
