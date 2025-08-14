package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repository.UserRepositoryInterface {
	return &UserRepository{db: db}
}

func (repo *UserRepository) CreateUser(user *model.User) (model.User, error) {
	if err := repo.db.Create(user).Error; err != nil {
		return model.User{}, err
	}

	return *user, nil
}

func (repo *UserRepository) UpdateUser(id int, data *model.User) (model.User, error) {

	var user model.User
	if err := repo.db.First(&user, id).Error; err != nil {
		return model.User{}, err
	}

	// Update the user fields
	if err := repo.db.Model(&user).Updates(data).Error; err != nil {
		return model.User{}, err
	}

	return user, nil
}

func (repo *UserRepository) FindByIdUser(id int) (model.User, error) {
	var user model.User
	if err := repo.db.Preload("UserDetail").Preload("UserDocument").First(&user, id).Error; err != nil {
		return model.User{}, err
	}
	user.Password = ""
	return user, nil
}

func (repo *UserRepository) FindByEmailUser(email string) (model.User, error) {
	var user model.User
	if err := repo.db.Where("email = ?", email).First(&user).Error; err != nil {
		return model.User{}, err
	}
	return user, nil
}

func (repo *UserRepository) FindByUserName(userName string) (model.User, error) {
	var user model.User
	if err := repo.db.Where("user_name = ?", userName).First(&user).Error; err != nil {
		return model.User{}, err
	}
	user.Password = ""
	return user, nil
}
