package service

import (
	"worldstore-api/internal/constant"
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
)

type PaymentTransactionLogService struct {
	repo repository.PaymentTransactionLogRepoInterface
}

func NewPaymentTransactionLogService(repo repository.PaymentTransactionLogRepoInterface) *PaymentTransactionLogService {
	return &PaymentTransactionLogService{repo: repo}
}

func (service *PaymentTransactionLogService) CreatePaymentTransaction(data *model.PaymentTransactionLog) (model.PaymentTransactionLog, error) {
	return service.repo.CreatePaymentTransactionLog(data)
}

func (service *PaymentTransactionLogService) StartPaymentTransaction(paymentData string, transactionId int) (model.PaymentTransactionLog, error) {
	paymentTransaction := &model.PaymentTransactionLog{
		PaymentData:          paymentData,
		PaymentTransactionId: transactionId,
		PaymentStatus:        constant.PaymentStatusStarted,
	}
	return service.repo.CreatePaymentTransactionLog(paymentTransaction)
}

func (service *PaymentTransactionLogService) ProcessPaymentTransaction(paymentData string, transactionId int) (model.PaymentTransactionLog, error) {
	paymentTransaction := &model.PaymentTransactionLog{
		PaymentData:          paymentData,
		PaymentTransactionId: transactionId,
		PaymentStatus:        constant.PaymentStatusProcessing,
	}
	return service.repo.CreatePaymentTransactionLog(paymentTransaction)
}

func (service *PaymentTransactionLogService) CompletePaymentTransaction(paymentData string, transactionId int) (model.PaymentTransactionLog, error) {
	paymentTransaction := &model.PaymentTransactionLog{
		PaymentData:          paymentData,
		PaymentTransactionId: transactionId,
		PaymentStatus:        constant.PaymentStatusCompleted,
	}
	return service.repo.CreatePaymentTransactionLog(paymentTransaction)
}
