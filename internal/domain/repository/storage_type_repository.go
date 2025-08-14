package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/pkg/pagination"
)

type StorageTypeRepoInterface interface {
	FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.StorageType], error)
	FindById(id int) (model.StorageType, error)
}
