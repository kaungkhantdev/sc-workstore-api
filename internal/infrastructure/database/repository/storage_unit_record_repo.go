package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"

	"gorm.io/gorm"
)

type StorageUnitRecordRepoository struct {
	db *gorm.DB
}

func NewStorageUnitRecordRepository(db *gorm.DB) repository.StorageUnitRecordReopInterface {
	return &StorageUnitRecordRepoository{db: db}
}

func (repo *StorageUnitRecordRepoository) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.StorageUnitRecord], error) {
	return pagination.GetPaginatedItems(repo.db, model.StorageUnitRecord{}, page, pageSize, nil, nil)
}

func (repo *StorageUnitRecordRepoository) FindById(id int) (model.StorageUnitRecord, error) {
	var storageUnitRecord model.StorageUnitRecord
	if err := repo.db.First(&storageUnitRecord, id).Error; err != nil {
		return model.StorageUnitRecord{}, err
	}

	return storageUnitRecord, nil
}

func (repo *StorageUnitRecordRepoository) CreateRecord(data *model.StorageUnitRecord) (model.StorageUnitRecord, error) {
	if err := repo.db.Create(data).Error; err != nil {
		return model.StorageUnitRecord{}, err
	}

	return *data, nil
}
