package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"

	"gorm.io/gorm"
)

type UnitServiceRepository struct {
	db *gorm.DB
}

func NewUnitServiceRepository(db *gorm.DB) repository.UnitServiceRepoInterface {
	return &UnitServiceRepository{db: db}
}

func (repo *UnitServiceRepository) FindByStorageUnitId(id int) ([]model.UnitService, error) {
	var unitServices []model.UnitService
	if err := repo.db.
		Preload("StorageService").
		Where("storage_unit_id = ?", id).
		Find(&unitServices).Error; err != nil {
		return []model.UnitService{}, err
	}

	return unitServices, nil
}
