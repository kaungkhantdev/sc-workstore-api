package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/pkg/pagination"
)

type StorageUnitRecordReopInterface interface {
	FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.StorageUnitRecord], error)
	FindById(id int) (model.StorageUnitRecord, error)

	CreateRecord(data *model.StorageUnitRecord) (model.StorageUnitRecord, error)
}
