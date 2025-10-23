package command

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()

	validate.RegisterValidation("userCode", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[A-Z0-9]+$`)
		return re.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("contentCode", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[A-Z0-9]+$`)
		return re.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("contentType", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[A-Za-z0-9]+$`)
		return re.MatchString(fl.Field().String())
	})

}

type LikeCreatedCommand struct {
	UserCode    string `json:"user_code" validate:"required,min=3,max=20"`
	ContentCode string `json:"content_code" validate:"required,min=3,max=20"`
	ContentType string `json:"content_type" validation:"required,min=3,max=20"`
}

func (c *LikeCreatedCommand) Validate() error {
	return validate.Struct(c)
}
