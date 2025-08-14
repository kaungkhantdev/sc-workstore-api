package service

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"
)

type CountryService struct {
	repo repository.CountryRepoInterface
}

func NewCountryService(repo repository.CountryRepoInterface) *CountryService {
	return &CountryService{repo: repo}
}

func (service *CountryService) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.Country], error) {
	return service.repo.FindWithPagination(page, pageSize)
}

func (service *CountryService) FindById(id int) (model.Country, error) {
	return service.repo.FindById(id)
}
