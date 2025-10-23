package payload

type LikeDetailsPayload interface {
	GenerateLikeDetailsCode() (string, error)
}
