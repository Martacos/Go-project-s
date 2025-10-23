package dto

import "comment/query/api/response"

type AllLookupCommentDetailsResponse struct {
	Success                bool                              `json:"success"`
	CommentDetailsResponse []response.CommentDetailsResponse `json:"CommentDetailsResponses"`
}
