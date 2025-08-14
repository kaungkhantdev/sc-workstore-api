package service

import (
	"worldstore-api/internal/constant"
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
)

type PaymentTransactionService struct {
	repo                  repository.PaymentTransatcionRepoInterface
	paymentGatewayService *PaymentGatewayService
	bookingRepo           repository.BookingRepoInterface
}

func NewPaymentTransactionService(
	repo repository.PaymentTransatcionRepoInterface,
	paymentGatewayService *PaymentGatewayService,
	bookingRepo repository.BookingRepoInterface,
) *PaymentTransactionService {
	return &PaymentTransactionService{
		repo:                  repo,
		paymentGatewayService: paymentGatewayService,
		bookingRepo:           bookingRepo,
	}
}

func (service *PaymentTransactionService) CreatePaymentTransaction(data *model.PaymentTransaction) (model.PaymentTransaction, error) {
	return service.repo.CreatePaymentTransaction(data)
}

func (service *PaymentTransactionService) UpdatePaymentTransaction(id int, data *model.PaymentTransaction) (model.PaymentTransaction, error) {
	update, err := service.repo.UpdatePaymentTransaction(id, data)
	if err != nil {
		return model.PaymentTransaction{}, err
	}
	return update, nil
}

func (service *PaymentTransactionService) PendingPaymentTransaction(
	amount float64,
	paymentGatewatId int,
	bookingId int,
) (model.PaymentTransaction, error) {

	paymentGateway, err := service.paymentGatewayService.FindById(paymentGatewatId)
	if err != nil {
		return model.PaymentTransaction{}, err
	}

	booking, err := service.bookingRepo.FindById(bookingId)
	if err != nil {
		return model.PaymentTransaction{}, err
	}

	data := &model.PaymentTransaction{
		PaymentStatus:  constant.PaymentStatusPending,
		PaymentGateway: &paymentGateway,
		Booking:        &booking,
		Amount:         amount,
	}
	pending, err := service.repo.CreatePaymentTransaction(data)
	if err != nil {
		return model.PaymentTransaction{}, err
	}
	return pending, nil
}

func (service *PaymentTransactionService) SuccessPaymentTransaction(
	id int,
	currency string,
	externalTransactionId string,
	paymentMethod string,
) (model.PaymentTransaction, error) {

	data := &model.PaymentTransaction{
		PaymentStatus:         constant.PaymentStatusSuccess,
		Currency:              currency,
		ExternalTransactionID: &externalTransactionId,
		PaymentMethod:         paymentMethod,
	}
	success, err := service.repo.UpdatePaymentTransaction(id, data)
	if err != nil {
		return model.PaymentTransaction{}, err
	}
	return success, nil
}
