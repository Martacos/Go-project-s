package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ShareDetails struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	ShareDetailsCode string             `bson:"shareDetailsCode" json:"share_details_code"`
	ShareCode        string             `bson:"shareCode" json:"share_code"`
	SendCode         string             `bson:"sendCode" json:"send_code"`
	ReceiveCode      string             `bson:"receiveCode" json:"receive_code"`
	CreatedAt        time.Time          `bson:"createdAt" json:"created_at"`
	UpdatedAt        time.Time          `bson:"updatedAt" json:"updated_at"`
}
