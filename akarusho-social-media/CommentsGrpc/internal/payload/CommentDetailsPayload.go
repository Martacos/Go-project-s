package payload

type CommentDetailsPayload interface {
	GenerateCommentDetailsCode() (string, error)
}
