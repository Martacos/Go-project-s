package model

type Like struct {
	LikeId      string `gorm:"type:char(36);primaryKey" json:"like_id"`
	LikeCode    string `gorm:"unique;not null" json:"like_code"`
	LikeType    string `gorm:"not null" json:"like_type"`
	ContentCode string `gorm:"not null" json:"content_code"`
	Count       string `gorm:"not null" json:"count"`
}
