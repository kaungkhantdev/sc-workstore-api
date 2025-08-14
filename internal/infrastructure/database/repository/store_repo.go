package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"

	"gorm.io/gorm"
)

type StoreRepository struct {
	db *gorm.DB
}

func NewStoreRepository(db *gorm.DB) repository.StoreRepoInterface {
	return &StoreRepository{db: db}
}

func (repo *StoreRepository) FindById(id int) (model.Store, error) {
	var store model.Store
	if err := repo.db.First(&store, id).Error; err != nil {
		return model.Store{}, err
	}
	return store, nil
}

func (repo *StoreRepository) FindBySlug(slug string) (model.Store, error) {
	var store model.Store
	if err := repo.db.Preload("StorageType").Preload("StoreAmentity").Where("slug = ?", slug).First(&store).Error; err != nil {
		return model.Store{}, err
	}
	return store, nil
}

func (repo *StoreRepository) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.Store], error) {
	return pagination.GetPaginatedItems(repo.db, model.Store{}, page, pageSize, nil, nil)
}
