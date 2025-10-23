package dto

import "comment/query/api/response"

type AllLookupCommentResponse struct {
	Success         bool                       `json:"success"`
	CommentResponse []response.CommentResponse `json:"CommentResponses"`
}
