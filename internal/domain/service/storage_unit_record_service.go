package service

import (
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/domain/repository"
)

type StorageUnitRecordService struct {
	repo repository.StorageUnitRecordReopInterface
}

func NewStorageUnitRecordService(repo repository.StorageUnitRecordReopInterface) *StorageUnitRecordService {
	return &StorageUnitRecordService{repo: repo}
}

func (serice *StorageUnitRecordService) CreateRecord(data *model.StorageUnitRecord) (model.StorageUnitRecord, error) {
	return serice.repo.CreateRecord(data)
}
