package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"

	"gorm.io/gorm"
)

type TimezoneRepository struct {
	db *gorm.DB
}

func NewTimezoneRepository(db *gorm.DB) repository.TimezoneRepoInterface {
	return &TimezoneRepository{db: db}
}

func (repo *TimezoneRepository) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.Timezone], error) {
	return pagination.GetPaginatedItems(repo.db, model.Timezone{}, page, pageSize, nil, nil)
}

func (repo *TimezoneRepository) FindById(id int) (model.Timezone, error) {
	var timezone model.Timezone
	if err := repo.db.First(&timezone, id).Error; err != nil {
		return model.Timezone{}, err
	}

	return timezone, nil
}
