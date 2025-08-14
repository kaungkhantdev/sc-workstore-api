package repository

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"

	"gorm.io/gorm"
)

type PaymentTransactionLogRepository struct {
	db *gorm.DB
}

func NewPaymentTransactionLogRepository(db *gorm.DB) repository.PaymentTransactionLogRepoInterface {
	return &PaymentTransactionLogRepository{db: db}
}

func (repo *PaymentTransactionLogRepository) CreatePaymentTransactionLog(data *model.PaymentTransactionLog) (model.PaymentTransactionLog, error) {
	if err := repo.db.Create(data).Error; err != nil {
		return model.PaymentTransactionLog{}, err
	}

	return *data, nil
}
