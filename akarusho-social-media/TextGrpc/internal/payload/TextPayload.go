package payload

type TextPayload interface {
	GetCode() (string, error)
}
