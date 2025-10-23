package payload

type CommentPayload interface {
	GenerateCommentCode() (string, error)
}
