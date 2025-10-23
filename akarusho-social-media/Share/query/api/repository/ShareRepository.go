package repository

import "share/core/model"

type ShareRepository interface {
	ExistByShareCode(shareCode string) (bool, error)
	ExistByContentCode(contentCode string) (bool, error)
	FindByShareCode(shareCode string) (*model.Share, error)
	FindByContentCode(contentCode string) (*model.Share, error)
	FindLastShare() ([]model.Share, error)
}
