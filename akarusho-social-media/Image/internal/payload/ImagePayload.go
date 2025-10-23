package payload

type ImagePayload interface {
	GetCode() (string, error)
}
