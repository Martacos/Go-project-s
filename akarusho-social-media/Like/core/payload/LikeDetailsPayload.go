package payload

type LikeDetailsPayload interface {
	ValidateLikeDetailsCode(likeDetailsCode string) error
	GenerateLikeDetailsCode() (string, error)
}
