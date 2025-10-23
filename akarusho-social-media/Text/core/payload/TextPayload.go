package payload

type TextPayload interface {
	RegexpTextCode(textCode string) error
	UpdatedException(textCode string) error
	GetCode() (string, error)
}
