package repository

import "worldstore-api/internal/domain/model"

type PaymentGatewayRepoInterface interface {
	FindById(id int) (model.PaymentGateway, error)
	FindByActive() (model.PaymentGateway, error)
}
