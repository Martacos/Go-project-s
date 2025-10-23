package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Text struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	TextCode  string             `bson:"textCode" json:"text_code"`
	UserCode  string             `bson:"userCode" json:"user_code"`
	Contenu   string             `bson:"contenu" json:"contenu"`
	CreatedAt time.Time          `bson:"createdAt" json:"created_at"`
	UpdatedAt time.Time          `bson:"updatedAt" json:"updated_at"`
}
