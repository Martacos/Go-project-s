package dto

import "like/query/api/response"

type AllLookupLikeResponse struct {
	Success      bool                    `json:"success"`
	LikeResponse []response.LikeResponse `json:"LikeResponses"`
}
