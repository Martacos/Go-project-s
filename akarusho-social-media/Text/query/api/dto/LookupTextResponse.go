package dto

import "text/query/api/response"

type LookupTextResponse struct {
	Success      bool                    `json:"success"`
	TextResponse []response.TextResponse `json:"TextResponse"`
}
