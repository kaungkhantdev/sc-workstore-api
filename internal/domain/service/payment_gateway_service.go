package service

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
)

type PaymentGatewayService struct {
	repo repository.PaymentGatewayRepoInterface
}

func NewPaymentGatewayService(repo repository.PaymentGatewayRepoInterface) *PaymentGatewayService {
	return &PaymentGatewayService{repo: repo}
}

func (service *PaymentGatewayService) FindById(id int) (model.PaymentGateway, error) {
	return service.repo.FindById(id)
}

func (service *PaymentGatewayService) FindByActive() (model.PaymentGateway, error) {
	return service.repo.FindByActive()
}
