package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"

	"gorm.io/gorm"
)

type CountryRepository struct {
	db *gorm.DB
}

func NewCountryRepository(db *gorm.DB) repository.CountryRepoInterface {
	return &CountryRepository{db: db}
}

func (repo *CountryRepository) CreateCountry(country *model.Country) (model.Country, error) {
	if err := repo.db.Create(country).Error; err != nil {
		return model.Country{}, err
	}

	return *country, nil
}

func (repo *CountryRepository) UpdateCountry(id int, data *model.Country) (model.Country, error) {
	var country model.Country
	if err := repo.db.First(&country, id).Error; err != nil {
		return model.Country{}, err
	}

	if err := repo.db.Model(&country).Updates(data).Error; err != nil {
		return model.Country{}, err
	}

	return country, nil
}

func (repo *CountryRepository) FindById(id int) (model.Country, error) {
	var country model.Country
	if err := repo.db.First(&country, id).Error; err != nil {
		return model.Country{}, err
	}
	return country, nil
}

func (repo *CountryRepository) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.Country], error) {
	return pagination.GetPaginatedItems(repo.db, model.Country{}, page, pageSize, nil, nil)
}
