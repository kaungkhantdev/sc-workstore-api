package service

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"
)

type StorageTypeService struct {
	repo repository.StorageTypeRepoInterface
}

func NewStorageTypeService(repo repository.StorageTypeRepoInterface) *StorageTypeService {
	return &StorageTypeService{repo: repo}
}

func (service *StorageTypeService) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.StorageType], error) {
	return service.repo.FindWithPagination(page, pageSize)
}

func (service *StorageTypeService) FindById(id int) (model.StorageType, error) {
	return service.repo.FindById(id)
}
