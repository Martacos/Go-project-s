package payload

type LikePayload interface {
	ValidateLikeCode(likeCode string) error
	VerifyUniqueLike(contentCode string, userCode string) error
	GenerateLikeCode() (string, error)
}
