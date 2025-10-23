package dto

import "share/query/api/response"

type LookupShareDetailsResponse struct {
	Success              bool                            `json:"success"`
	ShareDetailsResponse []response.ShareDetailsResponse `json:"ShareDetailsResponse"`
}
