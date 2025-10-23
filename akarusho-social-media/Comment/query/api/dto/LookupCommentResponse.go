package dto

import "comment/query/api/response"

type LookupCommentResponse struct {
	Success         bool                       `json:"success"`
	CommentResponse []response.CommentResponse `json:"CommentResponse"`
}
