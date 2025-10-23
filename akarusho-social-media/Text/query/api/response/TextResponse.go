package response

type TextResponse struct {
	TextId          string `json:"text_id"`
	TextCode        string `json:"text_code"`
	UserCode        string `json:"user_code"`
	Contenu         string `json:"contenu"`
	LogCreatedAt    string `json:"log_created_at"`
	LogCreatedYear  string `json:"log_created_year"`
	LogCreatedMouth string `json:"log_created_mouth"`
	LogCreatedDay   string `json:"log_created_day"`
	LogUpdatedAt    string `json:"log_updated_AT"`
}
