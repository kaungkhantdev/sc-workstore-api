package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/pkg/pagination"
)

type BookingRepoInterface interface {
	CreateBooking(data *model.Booking) (model.Booking, error)
	FindById(id int) (model.Booking, error)
	UpdateBooking(id int, data *model.Booking) (model.Booking, error)
	FindByUserIdWithPagination(reserve bool, userId, page, pageSize int) (*pagination.PaginatedResponse[model.Booking], error)
}
