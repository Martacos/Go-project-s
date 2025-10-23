package response

type CommentDetailsResponse struct {
	CommentDetailsId   string `json:"comment_details_id"`
	CommentDetailsCode string `json:"comment_details_code"`
	CommentCode        string `json:"comment_code"`
	UserCode           string `json:"user_code"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}
