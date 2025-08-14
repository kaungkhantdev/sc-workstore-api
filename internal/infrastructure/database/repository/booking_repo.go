package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"

	"gorm.io/gorm"
)

type BookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) repository.BookingRepoInterface {
	return &BookingRepository{db: db}
}

func (repo *BookingRepository) CreateBooking(data *model.Booking) (model.Booking, error) {
	if err := repo.db.Create(data).Error; err != nil {
		return model.Booking{}, err
	}

	return *data, nil
}

func (repo *BookingRepository) FindById(id int) (model.Booking, error) {
	var booking model.Booking
	if err := repo.db.
		Preload("StorageUnit").
		Preload("PaymentTransactions").First(&booking, id).
		Error; err != nil {
		return model.Booking{}, err
	}

	return booking, nil
}

func (repo *BookingRepository) UpdateBooking(id int, data *model.Booking) (model.Booking, error) {
	if err := repo.db.Model(&model.Booking{}).Where("id = ?", id).Updates(data).Error; err != nil {
		return model.Booking{}, err
	}

	return *data, nil
}

func (repo *BookingRepository) FindByUserIdWithPagination(reserve bool, userId, page, pageSize int) (*pagination.PaginatedResponse[model.Booking], error) {
	var conditions = map[string]interface{}{
		"user_id": userId,
		"reserve": reserve,
	}

	var preloads = []string{"StorageUnit"}

	return pagination.GetPaginatedItems(repo.db, model.Booking{}, page, pageSize, preloads, conditions)
}
