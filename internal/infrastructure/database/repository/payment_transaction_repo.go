package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"

	"gorm.io/gorm"
)

type PaymentTransactionRepository struct {
	db *gorm.DB
}

func NewPaymentTransactionRepository(db *gorm.DB) repository.PaymentTransatcionRepoInterface {
	return &PaymentTransactionRepository{db: db}
}

func (repo *PaymentTransactionRepository) CreatePaymentTransaction(data *model.PaymentTransaction) (model.PaymentTransaction, error) {
	if err := repo.db.Create(data).Error; err != nil {
		return model.PaymentTransaction{}, err
	}

	return *data, nil
}

func (repo *PaymentTransactionRepository) UpdatePaymentTransaction(id int, data *model.PaymentTransaction) (model.PaymentTransaction, error) {

	var paymentTransaction model.PaymentTransaction
	if err := repo.db.First(&paymentTransaction, id).Error; err != nil {
		return model.PaymentTransaction{}, err
	}

	// Update the paymentTransaction fields
	if err := repo.db.Model(&paymentTransaction).Updates(data).Error; err != nil {
		return model.PaymentTransaction{}, err
	}

	return paymentTransaction, nil
}
