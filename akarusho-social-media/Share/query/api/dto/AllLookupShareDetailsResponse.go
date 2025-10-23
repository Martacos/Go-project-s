package dto

import "share/query/api/response"

type AllLookupShareDetailsResponse struct {
	Success              bool                            `json:"success"`
	ShareDetailsResponse []response.ShareDetailsResponse `json:"ShareDetailsResponses"`
}
