package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/pkg/pagination"
)

type CountryRepoInterface interface {
	CreateCountry(data *model.Country) (model.Country, error)
	UpdateCountry(id int, data *model.Country) (model.Country, error)
	FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.Country], error)
	FindById(id int) (model.Country, error)
}
