package repository

import "worldstore-api/internal/domain/model"

type PaymentTransactionLogRepoInterface interface {
	CreatePaymentTransactionLog(data *model.PaymentTransactionLog) (model.PaymentTransactionLog, error)
}
