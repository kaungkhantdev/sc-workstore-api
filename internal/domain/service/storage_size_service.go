package service

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"
)

type StorageSizeService struct {
	repo repository.StorageSizeRepoInterface
}

func NewStorageSizeService(repo repository.StorageSizeRepoInterface) *StorageSizeService {
	return &StorageSizeService{repo: repo}
}

func (service *StorageSizeService) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.StorageSize], error) {
	return service.repo.FindWithPagination(page, pageSize)
}

func (service *StorageSizeService) FindById(id int) (model.StorageSize, error) {
	return service.repo.FindById(id)
}
