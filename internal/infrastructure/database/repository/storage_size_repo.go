package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"

	"gorm.io/gorm"
)

type StorageSizeRepository struct {
	db *gorm.DB
}

func NewStorageSizeRepository(db *gorm.DB) repository.StorageSizeRepoInterface {
	return &StorageSizeRepository{db: db}
}

func (repo *StorageSizeRepository) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.StorageSize], error) {
	return pagination.GetPaginatedItems(repo.db, model.StorageSize{}, page, pageSize, nil, nil)
}

func (repo *StorageSizeRepository) FindById(id int) (model.StorageSize, error) {
	var storageSize model.StorageSize
	if err := repo.db.First(&storageSize, id).Error; err != nil {
		return model.StorageSize{}, err
	}

	return storageSize, nil
}
