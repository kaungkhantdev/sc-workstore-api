package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"

	"gorm.io/gorm"
)

type StorageTypeRepository struct {
	db *gorm.DB
}

func NewStorageTypeRepository(db *gorm.DB) repository.StorageTypeRepoInterface {
	return &StorageTypeRepository{db: db}
}

func (repo *StorageTypeRepository) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.StorageType], error) {
	return pagination.GetPaginatedItems(repo.db, model.StorageType{}, page, pageSize, nil, nil)
}

func (repo *StorageTypeRepository) FindById(id int) (model.StorageType, error) {
	var storageType model.StorageType
	if err := repo.db.Preload("StoreSize").First(&storageType, id).Error; err != nil {
		return model.StorageType{}, err
	}

	return storageType, nil
}
