package service

import (
	"errors"
	"fmt"
	"time"
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/internal/handler/rest/dto"
	"worldstore-api/pkg/pagination"
)

type BookingService struct {
	repo               repository.BookingRepoInterface
	storageUnitService *StorageUnitService
	paymentService     *PaymentService
}

type MoveDates struct {
	MoveInDate  string `json:"moveInDate"`
	MoveOutDate string `json:"moveOutDate"`
}

func NewBookingService(
	repo repository.BookingRepoInterface,
	storageUnitService *StorageUnitService,
	paymentService *PaymentService) *BookingService {
	return &BookingService{
		repo:               repo,
		storageUnitService: storageUnitService,
		paymentService:     paymentService,
	}
}

func (service *BookingService) CalculateMoveInAndOut(moveInStr string) (*MoveDates, error) {
	// Parse the string into a time.Time object
	moveIn, err := time.Parse("2006-01-02", moveInStr)
	if err != nil {
		return nil, fmt.Errorf("error parsing move-in date: %v", err)
	}

	// Calculate move-out date by adding 1 month
	moveOut := moveIn.AddDate(0, 1, 0)

	// Return move-in and move-out dates as a map
	return &MoveDates{
		MoveInDate:  moveIn.Format("2006-01-02"),
		MoveOutDate: moveOut.Format("2006-01-02"),
	}, nil
}

func (service *BookingService) BookAndReserve(data *dto.BookAndReserveRequest, userId int) (string, error) {
	// Validate input data
	if data.MoveIn == "" {
		return "", errors.New("move-in date is required")
	}
	if data.StorageUnitId == 0 {
		return "", errors.New("invalid storage unit")
	}

	// Calculate move-in and move-out dates
	moveDates, err := service.calculateMoveDates(data.MoveIn)
	if err != nil {
		return "", err
	}

	// Check availability of the storage unit
	if err := service.checkStorageUnitAvailability(data.StorageUnitId); err != nil {
		return "", err
	}

	// Create the booking
	createdBooking, err := service.SaveBooking(data, moveDates, userId)
	if err != nil {
		return "", err
	}

	if data.Reserve == false {
		// Handle reserve-related logic here
		fmt.Println("Booking created successfully for UserID:", userId, createdBooking.Total)
		// paymentTransaction,
		// Return payment URL or other relevant info
		paymentUrl, err := service.getPaymentURL(createdBooking.Total, "SGD", createdBooking.ID)
		if err != nil {
			return "", err
		}

		return paymentUrl, nil
	}

	return "Successfully Reserved.", nil
}

// Helper function to calculate move-in and move-out dates
func (service *BookingService) calculateMoveDates(moveInStr string) (*MoveDates, error) {
	moveDates, err := service.CalculateMoveInAndOut(moveInStr)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate move-in/out dates: %w", err)
	}
	return moveDates, nil
}

func (service *BookingService) checkStorageUnitAvailability(storageUnitId int) error {
	isAvailable, err := service.storageUnitService.IsAvailable(storageUnitId)
	if err != nil {
		return fmt.Errorf("failed to check availability: %w", err)
	}

	if !isAvailable {
		return errors.New("the selected storage unit is not available")
	}
	return nil
}

func (service *BookingService) SaveBooking(data *dto.BookAndReserveRequest, moveDates *MoveDates, userId int) (*model.Booking, error) {
	storageUnitData, err := service.storageUnitService.FindByIdAndCalcuatePrice(data.StorageUnitId)
	if err != nil {
		return nil, fmt.Errorf("failed to find storage unit: %w", err)
	}

	// Assert storageUnitData to be a map
	storageUnitDataMap, ok := storageUnitData.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("expected storageUnitData to be a map, but got %T", storageUnitData)
	}
	builtBooking := &model.Booking{
		MoveIn:            moveDates.MoveInDate,
		MoveOut:           moveDates.MoveOutDate,
		Reserve:           data.Reserve,
		StorageUnitId:     data.StorageUnitId,
		UserId:            userId,
		TaxAmount:         storageUnitDataMap["tax_total"].(float64),
		TaxRatePercentage: storageUnitDataMap["tax_percentage"].(string),
		SubTotal:          storageUnitDataMap["sub_total"].(float64),
		Total:             storageUnitDataMap["total"].(float64),
		PaymentStatus:     model.PaymentStatusPending,
		BookingStatus:     model.BookingStatusPending,
	}

	createdBooking, err := service.CreateBooking(builtBooking)
	if err != nil {
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}

	return &createdBooking, nil
}

func (service *BookingService) getPaymentURL(amount float64, currency string, bookingId int) (string, error) {

	paymentURL, err := service.paymentService.Checkout(amount, currency, bookingId)
	if err != nil {
		return "", err
	}
	// You can customize this function to return a payment URL
	// For now, it returns a static URL
	return paymentURL, nil
}

func (service *BookingService) CreateBooking(data *model.Booking) (model.Booking, error) {
	return service.repo.CreateBooking(data)
}

func (service *BookingService) UpdateBooking(id int, data *model.Booking) (model.Booking, error) {
	if _, err := service.repo.UpdateBooking(id, data); err != nil {
		return model.Booking{}, err
	}
	return service.repo.FindById(id)
}

func (service *BookingService) ChangeReserveToBooking(id int, reserve bool) (string, error) {
	booking, err := service.repo.FindById(id)
	if err != nil {
		return "", err
	}

	if booking.Reserve == reserve {
		return "", errors.New("This booking have already booked.")
	}

	updateData := &model.Booking{Reserve: reserve}
	if _, err := service.repo.UpdateBooking(id, updateData); err != nil {
		return "", err
	}

	// paymentTransaction,
	// Return payment URL or other relevant info
	paymentUrl, err := service.getPaymentURL(booking.Total, "SGD", booking.ID)
	if err != nil {
		return "", err
	}

	return paymentUrl, nil
}

func (service *BookingService) FindById(id int) (model.Booking, error) {
	return service.repo.FindById(id)
}

func (service *BookingService) FindByUserIdWithPagination(reserve bool, userId, page, pageSize int) (*pagination.PaginatedResponse[model.Booking], error) {
	return service.repo.FindByUserIdWithPagination(reserve, userId, page, pageSize)
}
