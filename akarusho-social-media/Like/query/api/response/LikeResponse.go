package response

type LikeResponse struct {
	LikeId      string `json:"like_id"`
	LikeCode    string `json:"like_code"`
	LikeType    string `json:"like_type"`
	ContentCode string `json:"content_code"`
	Count       string `json:"count"`
}
