package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/pkg/pagination"
)

type StorageSizeRepoInterface interface {
	FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.StorageSize], error)
	FindById(id int) (model.StorageSize, error)
}
