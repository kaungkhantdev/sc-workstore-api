package repository

import "worldstore-api/internal/domain/model"

type UserRepositoryInterface interface {
	CreateUser(data *model.User) (model.User, error)
	FindByIdUser(id int) (model.User, error)
	FindByEmailUser(email string) (model.User, error)
	UpdateUser(id int, data *model.User) (model.User, error)
	FindByUserName(userName string) (model.User, error)
}
