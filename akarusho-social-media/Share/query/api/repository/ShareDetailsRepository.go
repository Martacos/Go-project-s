package repository

import "share/core/model"

type ShareDetailsRepository interface {
	ExistsByShareDetails(shareDetailsCode string) (bool, error)
	FindByShareDetails(shareDetailsCode string) (*model.ShareDetails, error)
	FindLastShareDetails() ([]model.ShareDetails, error)
}
