package repository

import "text/core/model"

type TextRepository interface {
	FindLastText() (*model.Text, error)
	FindByTextCode(textCode string) (*model.Text, error)
}
