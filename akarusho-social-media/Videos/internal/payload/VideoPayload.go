package payload

type VideoPayload interface {
	GetCode() (string, error)
}
