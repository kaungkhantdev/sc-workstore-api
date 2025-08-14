package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/pkg/pagination"
)

type TimezoneRepoInterface interface {
	FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.Timezone], error)
	FindById(id int) (model.Timezone, error)
}
