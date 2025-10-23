package response

type ShareDetailsResponse struct {
	ShareDetailsId   string `json:"share_details_id"`
	ShareDetailsCode string `json:"share_details_code"`
	ShareCode        string `json:"share_code"`
	SendCode         string `json:"send_code"`
	ReceiveCode      string `json:"receive_code"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}
