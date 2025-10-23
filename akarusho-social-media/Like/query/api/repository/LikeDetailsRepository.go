package repository

import "like/core/model"

type LikeDetailsRepository interface {
	ExistByUserCode(userCode string) (bool, error)
	ExistByUserCodeAndContentCode(userCode string, contentCode string) (bool, error)
	FindByLikeDetailsCode(likeDetailsCode string) (*model.LikeDetails, error)
	FindLastLikeDetails() ([]model.LikeDetails, error)
}
