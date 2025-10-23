package payload

type ShareDetailsPayload interface {
	GenerateShareDetailsCode() (string, error)
}
