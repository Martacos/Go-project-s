package model

type LikeDetails struct {
	LikeDetailsId   string `gorm:"type:char(36);primaryKey;unique;not null" json:"like_details_id"`
	LikeDetailsCode string `gorm:"unique;not null" json:"like_details_code"`
	LikeCode        string `gorm:"not null" json:"like_code"`
	UserCode        string `gorm:"not null" json:"user_code"`
	LogCreatedAt    string `gorm:"not null" json:"log_created_at"`
	LogUpdatedAt    string `gorm:"not null" json:"log_updated_at"`
}
