package repository

import "worldstore-api/internal/domain/model"

type UserDetailRepositoryInterface interface {
	CreateUserDetail(data *model.UserDetail) (model.UserDetail, error)
	FindById(id int) (model.UserDetail, error)
	UpdateUserDetail(id int, data *model.UserDetail) (model.UserDetail, error)
}
