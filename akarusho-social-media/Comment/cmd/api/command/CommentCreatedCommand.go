package command

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()

	validate.RegisterValidation("contentCode", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[A-Za-z0-9]+$`)
		return re.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("userCode", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[A-Z0-9]+$`)
		return re.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("commentType", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[A-Za-z0-9]+$`)
		return re.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("comment", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[\p{L}0-9 ',.-]+$`)
		return re.MatchString(fl.Field().String())
	})

}

type CommentCreatedCommand struct {
	ContentCode string `json:"content_code" validate:"required,min=5,max=20"`
	UserCode    string `json:"user_code" validate:"required,min=3,max=20"`
	CommentType string `json:"comment_type" validate:"required,min=2,max=30"`
	Comment     string `json:"comment" validate:"required,min=2,max=300"`
}

func (c *CommentCreatedCommand) Validate() error {
	return validate.Struct(c)
}
