package service

import (
	"strconv"
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
	"worldstore-api/pkg/pagination"
	"worldstore-api/utils"
)

type StorageUnitService struct {
	repo               repository.StorageUnitRepoInterface
	unitServiceRepo    repository.UnitServiceRepoInterface
	paymentGatewayRepo repository.PaymentGatewayRepoInterface
}

func NewStorageUnitService(
	repo repository.StorageUnitRepoInterface,
	unitServiceRepo repository.UnitServiceRepoInterface,
	paymentGatewayRepo repository.PaymentGatewayRepoInterface,
) *StorageUnitService {
	return &StorageUnitService{
		repo:               repo,
		unitServiceRepo:    unitServiceRepo,
		paymentGatewayRepo: paymentGatewayRepo,
	}
}

func (service *StorageUnitService) FindWithPagination(page, pageSize int) (*pagination.PaginatedResponse[model.StorageUnit], error) {
	return service.repo.FindWithPagination(page, pageSize)
}

func (service *StorageUnitService) FindByIdAndCalcuatePrice(id int) (interface{}, error) {
	storageUnit, err := service.repo.FindById(id)
	if err != nil {
		return nil, err
	}

	services, err := service.unitServiceRepo.FindByStorageUnitId(id)
	if err != nil {
		return nil, err
	}

	// get total cost
	paymentGateway, err := service.paymentGatewayRepo.FindByActive()
	if err != nil {
		return nil, err
	}

	var subTotal float64
	for _, service := range services {
		if service.Price > 0 {
			subTotal += service.Price
		} else {
			subTotal += service.StorageService.Price
		}

	}

	// string to float
	taxPercentage, err := strconv.ParseFloat(paymentGateway.TaxRatePercentage, 64)
	if err != nil {
		return nil, err
	}

	// add percentage
	var totalCost float64
	var taxTotal float64
	taxTotal = utils.CalculatePercentage(subTotal, taxPercentage)
	totalCost = subTotal + taxTotal

	data := map[string]interface{}{
		"storage_unit":   storageUnit,
		"services":       services,
		"tax_percentage": paymentGateway.TaxRatePercentage,
		"tax_total":      taxTotal,
		"sub_total":      subTotal,
		"total":          totalCost,
	}
	return data, nil
}

func (service *StorageUnitService) FindByStoreStorageTypeSize(storeId, storageTypeId, storageSizeId, page, pageSize int) (*pagination.PaginatedResponse[model.StorageUnit], error) {
	return service.repo.FindByStoreStorageTypeSize(storeId, storageTypeId, storageSizeId, page, pageSize)
}

func (service *StorageUnitService) IsAvailable(id int) (bool, error) {
	storageUnit, err := service.repo.FindById(id)
	if err != nil {
		return false, err
	}

	// check is IsAvaliable
	return storageUnit.Quntity > storageUnit.Occupied, nil
}
