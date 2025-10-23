package command

type LikeDisLikedCommand struct {
	UserCode    string `json:"user_code" validate:"required,min=3,max=20"`
	ContentCode string `json:"content_code" validate:"required,min=3,max=20"`
}

func (c *LikeDisLikedCommand) Validate() error {
	return validate.Struct(c)
}
