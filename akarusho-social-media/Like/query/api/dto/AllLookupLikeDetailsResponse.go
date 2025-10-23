package dto

import "like/query/api/response"

type AllLookupLikeDetailsResponse struct {
	Success             bool                           `json:"success"`
	LikeDetailsResponse []response.LikeDetailsResponse `json:"LikeDetailsResponses"`
}
