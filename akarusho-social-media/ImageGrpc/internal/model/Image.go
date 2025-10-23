package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type Image struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Code         string             `bson:"imageCode" json:"code"`
	UserCode     string             `bson:"userCode" json:"user_code"`
	PathImage    string             `bson:"pathImage" json:"pathImage"`
	Descriptions string             `bson:"descriptions" json:"descriptions"`
	SizeImage    int64              `bson:"sizeImage" json:"size_image"`
	CreatedAt    time.Time          `bson:"createdAt" json:"created_at"`
	UpdatedAt    time.Time          `bson:"updatedAt" json:"updated_at"`
}
