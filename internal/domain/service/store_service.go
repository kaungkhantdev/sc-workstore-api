package service

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"
)

type StoreService struct {
	repo repository.StoreRepoInterface
}

func NewStoreService(repo repository.StoreRepoInterface) *StoreService {
	return &StoreService{repo: repo}
}

func (service *StoreService) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.Store], error) {
	return service.repo.FindWithPagination(page, pageSize)
}

func (service *StoreService) FindById(id int) (model.Store, error) {
	return service.repo.FindById(id)
}

func (service *StoreService) FindBySlug(slug string) (model.Store, error) {
	return service.repo.FindBySlug(slug)
}
