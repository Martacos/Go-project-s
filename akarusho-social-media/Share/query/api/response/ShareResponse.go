package response

type ShareResponse struct {
	ShareId     string `json:"share_id"`
	ShareCode   string `json:"share_code"`
	ShareType   string `json:"share_type"`
	ContentCode string `json:"content_code"`
	ShareCount  string `json:"share_count"`
}
