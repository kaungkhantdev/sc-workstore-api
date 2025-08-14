package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"

	"gorm.io/gorm"
)

type PaymentGatewayRepository struct {
	db *gorm.DB
}

func NewPaymentGatewayRepository(db *gorm.DB) repository.PaymentGatewayRepoInterface {
	return &PaymentGatewayRepository{db: db}
}

func (repo *PaymentGatewayRepository) FindById(id int) (model.PaymentGateway, error) {
	var paymentGateway model.PaymentGateway
	if err := repo.db.First(&paymentGateway, id).Error; err != nil {
		return model.PaymentGateway{}, err
	}

	return paymentGateway, nil
}

func (repo *PaymentGatewayRepository) FindByActive() (model.PaymentGateway, error) {
	var paymentGateway model.PaymentGateway
	if err := repo.db.Where("active = 1").First(&paymentGateway).Error; err != nil {
		return model.PaymentGateway{}, err
	}

	return paymentGateway, nil
}
