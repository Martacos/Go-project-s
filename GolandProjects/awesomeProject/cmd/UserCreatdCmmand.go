package cmd

import (
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

type UserCreated struct {
	UserName string `json:"drug" validate:"required,uppercase,alphanum,min=6,max=20"`
	Address  string `json:"lot"`
}

func (c *UserCreated) Validate() error {
	return validate.Struct(c)
}
