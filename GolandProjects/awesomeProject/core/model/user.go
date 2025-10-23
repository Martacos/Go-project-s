package model

type user struct {
	UserId   string `gorm:"type:char(36);primaryKey;unique;not null" json:"userId"`
	UserName string `gorm:"not null" json:"userName"`
	Address  string `gorm:"not null" json:"address"`
}
