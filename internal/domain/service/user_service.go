package service

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/internal/handler/rest/dto"
)

type UserService struct {
	repo                 repository.UserRepositoryInterface
	userDetailRepository repository.UserDetailRepositoryInterface
}

func NewUserService(repo repository.UserRepositoryInterface, userDetailRepo repository.UserDetailRepositoryInterface) *UserService {
	return &UserService{
		repo:                 repo,
		userDetailRepository: userDetailRepo,
	}
}

func (service *UserService) CreateUser(data *model.User) (model.User, error) {
	newUser, err := service.repo.CreateUser(data)
	if err != nil {
		return model.User{}, err
	}
	return newUser, nil
}

func (service *UserService) FindOneById(id int) (model.User, error) {
	user, err := service.repo.FindByIdUser(id)
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

func (service *UserService) FindByEmailUser(email string) (model.User, error) {
	user, err := service.repo.FindByEmailUser(email)
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

func (service *UserService) FindByUserName(userName string) (model.User, error) {
	user, err := service.repo.FindByUserName(userName)
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

func (service *UserService) UpdateUser(id int, data *model.User) (model.User, error) {
	updateUser, err := service.repo.UpdateUser(id, data)
	if err != nil {
		return model.User{}, err
	}
	return updateUser, nil
}

func (service *UserService) UpdateUserWithDetail(id int, data *dto.UserUpdateRequest) (model.User, error) {
	user, err := service.repo.FindByIdUser(id)
	if err != nil {
		return model.User{}, err
	}

	userDetail := service.BuildUserDetail(data)
	if user.UserDetail != nil && user.UserDetail.ID != 0 {
		if _, err := service.userDetailRepository.UpdateUserDetail(user.UserDetail.ID, &userDetail); err != nil {
			return model.User{}, err
		}
	} else {

		if _, err := service.userDetailRepository.CreateUserDetail(&userDetail); err != nil {
			return model.User{}, err
		}
		if _, err := service.repo.UpdateUser(user.ID, &model.User{UserDetail: &userDetail}); err != nil {
			return model.User{}, err
		}
	}

	updatedUser := &model.User{}
	shouldUpdate := false

	if data.FirstName != "" {
		updatedUser.FirstName = data.FirstName
		shouldUpdate = true
	}
	if data.LastName != "" {
		updatedUser.LastName = data.LastName
		shouldUpdate = true
	}

	if shouldUpdate {
		if _, err := service.repo.UpdateUser(user.ID, updatedUser); err != nil {
			return model.User{}, err
		}
	}

	return service.FindOneById(id)
}

func (service *UserService) BuildUserDetail(data *dto.UserUpdateRequest) model.UserDetail {
	userDetail := &model.UserDetail{
		CompanyName:   data.CompanyName,
		Country:       data.Country,
		CountryCode:   data.CountryCode,
		Phone:         data.Phone,
		PostalCode:    data.PostalCode,
		Address:       data.Address,
		NricFinNumber: data.NricFinNumber,
		UenNumber:     data.UenNumber,
	}

	return *userDetail
}
