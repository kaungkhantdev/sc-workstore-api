package repository

import (
	"worldstore-api/internal/domain/model"
)

type UnitServiceRepoInterface interface {
	FindByStorageUnitId(id int) ([]model.UnitService, error)
}
