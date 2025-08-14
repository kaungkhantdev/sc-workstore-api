package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"

	"gorm.io/gorm"
)

type StorageUnitRepository struct {
	db *gorm.DB
}

func NewStorageUnitRepository(db *gorm.DB) repository.StorageUnitRepoInterface {
	return &StorageUnitRepository{db: db}
}

func (repo *StorageUnitRepository) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.StorageUnit], error) {
	return pagination.GetPaginatedItems(repo.db, model.StorageUnit{}, page, pageSize, nil, nil)
}

func (repo *StorageUnitRepository) FindById(id int) (model.StorageUnit, error) {
	var storageUnit model.StorageUnit
	if err := repo.db.Preload("StorageType").
		Preload("Store").
		Preload("StorageSize").
		Preload("StorageAmentity").
		First(&storageUnit, id).
		Error; err != nil {
		return model.StorageUnit{}, err
	}

	return storageUnit, nil
}

func (repo *StorageUnitRepository) FindByStoreStorageTypeSize(storeId, storageTypeId, storageSizeId, page, pageSize int) (*pagination.PaginatedResponse[model.StorageUnit], error) {
	var conditions = map[string]interface{}{
		"store_id":        storeId,
		"storage_type_id": storageTypeId,
		"storage_size_id": storageSizeId,
	}

	var preloads = []string{"StorageAmentity"}

	return pagination.GetPaginatedItems(repo.db, model.StorageUnit{}, page, pageSize, preloads, conditions)
}
