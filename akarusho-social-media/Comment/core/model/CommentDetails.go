package model

type CommentDetails struct {
	CommentDetailsId   string `gorm:"type:char(36);primaryKey;unique;not null" json:"comment_details_id"`
	CommentDetailsCode string `gorm:"unique;not null" json:"comment_details_code"`
	CommentCode        string `gorm:"not null" json:"comment_code"`
	UserCode           string `gorm:"not null" json:"user_code"`
	Comment            string `gorm:"not null" json:"comment"`
	CreatedAt          string `gorm:"not null" json:"created_at"`
	UpdatedAt          string `gorm:"not null" json:"updated_at"`
	DeletedAt          string `gorm:"not null" json:"deleted_at"`
}
