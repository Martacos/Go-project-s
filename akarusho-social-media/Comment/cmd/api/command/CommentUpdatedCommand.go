package command

type CommentUpdatedCommand struct {
	CommentCode string `json:"comment_code" validate:"required,min=3,max=20"`
	UserCode    string `json:"user_code" validate:"required,min=3,max=20"`
	CommentType string `json:"comment_type" validate:"required,min=2,max=30"`
	Comment     string `json:"comment" validate:"required,min=2,max=300"`
}

func (c *CommentUpdatedCommand) Validate() error {
	return validate.Struct(c)
}
