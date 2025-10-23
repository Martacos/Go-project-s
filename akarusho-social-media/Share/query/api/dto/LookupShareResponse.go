package dto

import "share/query/api/response"

type LookupShareResponse struct {
	Success       bool                     `json:"success"`
	ShareResponse []response.ShareResponse `json:"ShareResponse"`
}
