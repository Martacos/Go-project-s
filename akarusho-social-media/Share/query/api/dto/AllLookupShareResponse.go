package dto

import "share/query/api/response"

type AllLookupShareResponse struct {
	Success       bool                     `json:"success"`
	ShareResponse []response.ShareResponse `json:"ShareResponses"`
}
