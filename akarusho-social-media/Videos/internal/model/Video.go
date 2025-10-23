package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Video struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Code         string             `bson:"videoCode" json:"code"`
	UserCode     string             `bson:"userCode" json:"user_code"`
	PathVideo    string             `bson:"pathVideo" json:"pathVideo"`
	Descriptions string             `bson:"descriptions" json:"descriptions"`
	SizeVideo    int64              `bson:"sizeVideo" json:"size_video"`
	CreatedAt    time.Time          `bson:"createdAt" json:"created_at"`
	UpdatedAt    time.Time          `bson:"updatedAt" json:"updated_at"`
}
