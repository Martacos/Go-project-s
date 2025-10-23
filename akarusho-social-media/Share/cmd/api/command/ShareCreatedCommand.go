package command

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()

	validate.RegisterValidation("sendCode", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[A-Za-z0-9]+$`)
		return re.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("receiveCode", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[A-Za-z0-9]+$`)
		return re.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("shareType", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[A-Za-z0-9]+$`)
		return re.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("contentCode", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[A-Za-z0-9]+$`)
		return re.MatchString(fl.Field().String())
	})
}

type ShareCreatedCommand struct {
	SendCode    string `json:"send_code" validate:"required,min=3,max=20"`
	ReceiveCode string `json:"receive_code" validate:"required,min=3,max=20"`
	ShareType   string `json:"share_type" validate:"required,min=5,max=30"`
	ContentCode string `json:"content_code" validate:"required,min=5,max=30"`
}

func (c *ShareCreatedCommand) Validate() error {
	return validate.Struct(c)
}
