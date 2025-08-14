package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/pkg/pagination"
)

type StorageUnitRepoInterface interface {
	FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.StorageUnit], error)
	FindById(id int) (model.StorageUnit, error)
	FindByStoreStorageTypeSize(storeId, storageTypeId, storageSizeId, page, pageSize int) (*pagination.PaginatedResponse[model.StorageUnit], error)
}
