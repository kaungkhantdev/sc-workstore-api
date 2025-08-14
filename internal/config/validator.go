package config

import "worldstore-api/pkg/validator"

// InitValidatorConfig initializes validation.
func InitValidatorConfig() {
	validator.InitValidator()
}
