package command

type TextUpdatedCommand struct {
	TextCode string `json:"text_code" validate:"required,min=5,max=20"`
	UserCode string `json:"user_code" validate:"required,min=5,max=20"`
	Contenu  string `json:"contenu" validate:"required,min=3,max=500"`
}

func (c *TextUpdatedCommand) Validate() error {
	return validate.Struct(c)
}
