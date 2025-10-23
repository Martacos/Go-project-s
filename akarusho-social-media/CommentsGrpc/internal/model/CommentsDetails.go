package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CommentsDetails struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CommentDetailsCode string             `bson:"commentDetailsCode" json:"comment_details_code"`
	CommentCode        string             `bson:"commentCode" json:"comment_code"`
	UserCode           string             `bson:"userCode" json:"user_code"`
	Comment            string             `bson:"comment" json:"comment"`
	CreatedAt          time.Time          `bson:"createdAt" json:"created_at"`
	UpdatedAt          time.Time          `bson:"updatedAt" json:"updated_at"`
}
