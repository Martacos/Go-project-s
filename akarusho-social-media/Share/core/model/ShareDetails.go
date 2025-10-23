package model

type ShareDetails struct {
	ShareDetailsId   string `gorm:"type char(36);primaryKey;unique;not null" json:"share_details_id"`
	ShareDetailsCode string `gorm:"not null;unique" json:"share_details_code"`
	ShareCode        string `gorm:"not null" json:"share_code"`
	SendCode         string `gorm:"not null" json:"send_code"`
	ReceiveCode      string `gorm:"not null" json:"receive_code"`
	CreatedAt        string `gorm:"not null" json:"created_at"`
	UpdatedAt        string `gorm:"not null" json:"updated_at"`
}
