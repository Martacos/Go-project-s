package repository

import "like/core/model"

type LikeRepository interface {
	ExistsByLikeCode(likeCode string) (bool, error)
	ExistsByContentCode(contentCode string) (bool, error)
	FindByLikeCode(likeCode string) (*model.Like, error)
	FindByContentCode(contentCode string) (*model.Like, error)
	FindLastLike() ([]model.Like, error)
}
