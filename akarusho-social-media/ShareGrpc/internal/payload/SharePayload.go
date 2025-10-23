package payload

type SharePayload interface {
	GenerateShareCode() (string, error)
}
