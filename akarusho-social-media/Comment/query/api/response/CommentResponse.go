package response

type CommentResponse struct {
	CommentId    string `json:"comment_id"`
	CommentCode  string `json:"comment_code"`
	CommentType  string `json:"content_type"`
	ContentCode  string `json:"content_code"`
	CommentCount int64  `json:"count"`
}
