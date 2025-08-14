package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/pkg/pagination"
)

type StoreRepoInterface interface {
	FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.Store], error)
	FindById(id int) (model.Store, error)
	FindBySlug(slug string) (model.Store, error)
}
