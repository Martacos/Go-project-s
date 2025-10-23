package model

type Text struct {
	TextId          string `gorm:"type:char(36);primaryKey;unique;not null" json:"text_id"`
	TextCode        string `gorm:"not null;unique" json:"text_code"`
	UserCode        string `gorm:"not null" json:"user_code"`
	Contenu         string `gorm:"not null" json:"contenu"`
	LogCreatedAt    string `gorm:"not null" json:"log_created_at"`
	LogCreatedMouth string `gorm:"not null" json:"log_created_mouth"`
	LogCreatedYear  string `gorm:"not null" json:"log_created_year"`
	LogCreatedDay   string `gorm:"not null" json:"log_created_day"`
	LogUpdatedAt    string `gorm:"not null" json:"log_updated_at"`
}
