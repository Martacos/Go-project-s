package dto

import "text/query/api/response"

type AllLookupTextResponse struct {
	Success      bool                    `json:"success"`
	TextResponse []response.TextResponse `json:"TextResponses"`
}
