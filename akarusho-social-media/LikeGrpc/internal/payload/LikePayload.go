package payload

type LikePayload interface {
	GenerateLikeCode() (string, error)
}
