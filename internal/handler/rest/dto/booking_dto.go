package dto

type BookAndReserveRequest struct {
	MoveIn        string `json:"move_in" validate:"required,datetime=2006-01-02"` // Date format validation
	Reserve       bool   `json:"reserve" validate:"omitempty"`                    // Reserve should be true or false
	StorageUnitId int    `json:"storage_unit_id" validate:"required"`             // Storage unit ID must be provided
}

type ChangeReserveRequest struct {
	Reserve bool `json:"reserve" validate:"eq=false"` // Reserve should be true or false
}
