package model

type Share struct {
	ShareId     string `gorm:"type char(36);primaryKey;not null;unique" json:"share_id"`
	ShareCode   string `gorm:"not null;unique" json:"share_code"`
	ShareType   string `gorm:"not null" json:"share_type"`
	ContentCode string `gorm:"not null" json:"content_code"`
	ShareCount  string `gorm:"not null" json:"share_count"`
}
