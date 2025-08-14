package config

import (
	"worldstore-api/internal/domain/service"
	"worldstore-api/internal/infrastructure/database"
	"worldstore-api/internal/infrastructure/database/repository"
	"worldstore-api/pkg/mail"
)

type AppService struct {
	AuthService                  *service.AuthService
	UserService                  *service.UserService
	TimezoneService              *service.TimezoneService
	CountryService               *service.CountryService
	StoreService                 *service.StoreService
	StorageSizeService           *service.StorageSizeService
	StorageTypeService           *service.StorageTypeService
	StorageUnitService           *service.StorageUnitService
	BookingService               *service.BookingService
	PaymentService               *service.PaymentService
	PaymentTransactionService    *service.PaymentTransactionService
	PaymentTransactionLogService *service.PaymentTransactionLogService
	PaymentGatewayService        *service.PaymentGatewayService
}

func NewAppService() (*AppService, error) {

	// database connection
	DB, err := database.Connect()
	if err != nil {
		return nil, err
	}

	// Create an instance of EmailService
	emailConfig := mail.NewEmailConfig()
	emailService := mail.NewEmailService(emailConfig)

	InitValidatorConfig()

	UserRepo := repository.NewUserRepository(DB)
	UserDetailRepo := repository.NewUserDetailRepository(DB)
	UserService := service.NewUserService(UserRepo, UserDetailRepo)

	AuthService := service.NewAuthService(UserService, emailService)

	CountryRepo := repository.NewCountryRepository(DB)
	CountryService := service.NewCountryService(CountryRepo)

	StoreRepo := repository.NewStoreRepository(DB)
	StoreService := service.NewStoreService(StoreRepo)

	TimezoneRepo := repository.NewTimezoneRepository(DB)
	TimezoneService := service.NewTimezoneService(TimezoneRepo)

	StorageTypeRepo := repository.NewStorageTypeRepository(DB)
	StorageTypeService := service.NewStorageTypeService(StorageTypeRepo)

	StorageSizeRepo := repository.NewStorageSizeRepository(DB)
	StorageSizeService := service.NewStorageSizeService(StorageSizeRepo)

	UnitServiceRepo := repository.NewUnitServiceRepository(DB)

	PaymentGatewayRepo := repository.NewPaymentGatewayRepository(DB)
	PaymentTransactionRepo := repository.NewPaymentTransactionRepository(DB)
	PaymentTransactionLogRepo := repository.NewPaymentTransactionLogRepository(DB)

	PaymentGatewayService := service.NewPaymentGatewayService(PaymentGatewayRepo)
	PaymentTransactionLogService := service.NewPaymentTransactionLogService(PaymentTransactionLogRepo)

	StorageUnitRepo := repository.NewStorageUnitRepository(DB)
	StorageUnitService := service.NewStorageUnitService(StorageUnitRepo, UnitServiceRepo, PaymentGatewayRepo)
	BookingRepo := repository.NewBookingRepository(DB)

	PaymentTransactionService := service.NewPaymentTransactionService(PaymentTransactionRepo, PaymentGatewayService, BookingRepo)

	PaymentService := service.NewPaymentService(PaymentGatewayService, PaymentTransactionService, PaymentTransactionLogService)

	BookingService := service.NewBookingService(BookingRepo, StorageUnitService, PaymentService)

	return &AppService{
		AuthService:                  AuthService,
		UserService:                  UserService,
		TimezoneService:              TimezoneService,
		CountryService:               CountryService,
		StoreService:                 StoreService,
		StorageSizeService:           StorageSizeService,
		StorageTypeService:           StorageTypeService,
		StorageUnitService:           StorageUnitService,
		BookingService:               BookingService,
		PaymentService:               PaymentService,
		PaymentTransactionService:    PaymentTransactionService,
		PaymentTransactionLogService: PaymentTransactionLogService,
		PaymentGatewayService:        PaymentGatewayService,
	}, err

}
