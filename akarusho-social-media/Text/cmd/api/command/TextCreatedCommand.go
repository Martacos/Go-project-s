package command

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()

	validate.RegisterValidation("textCode", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[A-Z0-9]+$`)
		return re.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("userCode", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[A-Z0-9]+$`)
		return re.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("contenu", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[\p{L}0-9 ',.-]+$`)
		return re.MatchString(fl.Field().String())
	})

}

type TextCreatedCommand struct {
	UserCode string `json:"user_code" validate:"required, min=4,max=20"`
	Contenu  string `json:"contenu" validate:"required, min=2,max=1000"`
}

func (c *TextCreatedCommand) Validate() error {
	return validate.Struct(c)
}
