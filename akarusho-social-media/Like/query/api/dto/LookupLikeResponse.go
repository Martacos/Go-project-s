package dto

import "like/query/api/response"

type LookupLikeResponse struct {
	Success      bool                    `json:"success"`
	LikeResponse []response.LikeResponse `json:"LikeResponse"`
}
