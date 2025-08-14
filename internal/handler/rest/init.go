package rest

import (
	"worldstore-api/internal/config"
	"worldstore-api/internal/handler/rest/controller"
)

type RestInit struct {
	AuthController        *controller.AuthController
	UserController        *controller.UserController
	TimezoneController    *controller.TimezoneController
	CountryController     *controller.CountryController
	StoreController       *controller.StoreController
	StorageSizeController *controller.StorageSizeController
	StorageTypeController *controller.StorageTypeController
	StorageUnitController *controller.StorageUnitController
	BookingController     *controller.BookingController
	PaymentController     *controller.PaymentController
}

func NewRestInit() (*RestInit, error) {

	app, err := config.NewAppService()

	if err != nil {
		return &RestInit{}, err
	}

	config.InitValidatorConfig()

	UserController := controller.NewUserController(app.UserService)

	AuthController := controller.NewAuthController(app.AuthService)

	CountryController := controller.NewCountryController(app.CountryService)

	StoreController := controller.NewStoreController(app.StoreService)

	TimezoneController := controller.NewTimezoneController(app.TimezoneService)

	StorageTypeController := controller.NewStorageTypeController(app.StorageTypeService)

	StorageSizeController := controller.NewStorageSizeController(app.StorageSizeService)

	StorageUnitController := controller.NewStorageUnitController(app.StorageUnitService)

	BookingController := controller.NewBookingController(app.BookingService)

	PaymentController := controller.NewPaymentController(app.PaymentService)

	return &RestInit{
		UserController:        UserController,
		AuthController:        AuthController,
		CountryController:     CountryController,
		StoreController:       StoreController,
		TimezoneController:    TimezoneController,
		StorageTypeController: StorageTypeController,
		StorageSizeController: StorageSizeController,
		StorageUnitController: StorageUnitController,
		BookingController:     BookingController,
		PaymentController:     PaymentController,
	}, err

}
