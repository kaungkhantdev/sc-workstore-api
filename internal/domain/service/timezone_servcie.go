package service

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"
)

type TimezoneService struct {
	repo repository.TimezoneRepoInterface
}

func NewTimezoneService(repo repository.TimezoneRepoInterface) *TimezoneService {
	return &TimezoneService{repo: repo}
}

func (service *TimezoneService) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.Timezone], error) {
	return service.repo.FindWithPagination(page, pageSize)
}

func (service *TimezoneService) FindById(id int) (model.Timezone, error) {
	return service.repo.FindById(id)
}
