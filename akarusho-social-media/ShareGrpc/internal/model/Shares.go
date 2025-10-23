package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Shares struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	ShareCode   string             `bson:"shareCode" json:"share_code"`
	ContentCode string             `bson:"contentCode" json:"content_code"`
	ShareType   string             `bson:"shareType" json:"share_type"`
	ShareCount  int64              `bson:"shareCount" json:"share_count"`
	CreatedAt   time.Time          `bson:"createdAt" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updatedAt" json:"updated_at"`
}
