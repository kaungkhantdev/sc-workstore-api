package repository

import "worldstore-api/internal/domain/model"

type PaymentTransatcionRepoInterface interface {
	CreatePaymentTransaction(data *model.PaymentTransaction) (model.PaymentTransaction, error)
	UpdatePaymentTransaction(id int, data *model.PaymentTransaction) (model.PaymentTransaction, error)
}
