package dto

import "like/query/api/response"

type LookupLikeDetailsResponse struct {
	Success               bool                           `json:"success"`
	LookupDetailsResponse []response.LikeDetailsResponse `json:"LikeDetailsResponse"`
}
