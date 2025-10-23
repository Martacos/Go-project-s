package model

type Comment struct {
	CommentId    string `gorm:"type:char(36);primaryKey;unique;not null" json:"comment_id"`
	CommentCode  string `gorm:"unique; not null" json:"comment_code"`
	ContentCode  string `gorm:"not null" json:"content_code"`
	CommentType  string `gorm:"not null" json:"comment_type"`
	CommentCount int64  `gorm:"not null" json:"count"`
}
