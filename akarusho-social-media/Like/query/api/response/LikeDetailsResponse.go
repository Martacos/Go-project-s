package response

type LikeDetailsResponse struct {
	LikeDetailsId   string `json:"like_details_id"`
	LikeDetailsCode string `json:"like_details_code"`
	LikeCode        string `json:"like_code"`
	UserCode        string `json:"user_code"`
	LogCreatedAt    string `json:"log_created_at"`
	LogUpdatedAt    string `json:"log_updated_at"`
}
