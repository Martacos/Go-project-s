package dto

import "comment/query/api/response"

type LookupCommentDetailsResponse struct {
	Success                bool                              `json:"success"`
	CommentDetailsResponse []response.CommentDetailsResponse `json:"CommentDetailsResponse"`
}
