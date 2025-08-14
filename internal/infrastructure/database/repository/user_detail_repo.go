package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"

	"gorm.io/gorm"
)

type UserDetailRepository struct {
	db *gorm.DB
}

func NewUserDetailRepository(db *gorm.DB) repository.UserDetailRepositoryInterface {
	return &UserDetailRepository{db: db}
}

func (repo *UserDetailRepository) CreateUserDetail(user *model.UserDetail) (model.UserDetail, error) {
	if err := repo.db.Create(user).Error; err != nil {
		return model.UserDetail{}, err
	}

	return *user, nil
}

func (repo *UserDetailRepository) UpdateUserDetail(id int, data *model.UserDetail) (model.UserDetail, error) {

	var user model.UserDetail
	if err := repo.db.First(&user, id).Error; err != nil {
		return model.UserDetail{}, err
	}

	// Update the user fields
	if err := repo.db.Model(&user).Updates(data).Error; err != nil {
		return model.UserDetail{}, err
	}

	return user, nil
}

func (repo *UserDetailRepository) FindById(id int) (model.UserDetail, error) {
	var user model.UserDetail
	if err := repo.db.First(&user, id).Error; err != nil {
		return model.UserDetail{}, err
	}
	return user, nil
}
