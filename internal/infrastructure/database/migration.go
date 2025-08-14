package database

import (
	"fmt"
	"log"
	"worldstore-api/internal/domain/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Migration() {
	// Load database credentials from environment variables
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		username, password, host, port, dbname)

	// Establish connection to the database
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}

	log.Println("Successfully connected to the database.")

	// Run the migrations
	err = runMigrations(db)
	if err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	log.Println("Database migration completed successfully.")
}

func runMigrations(DB *gorm.DB) error {
	// Run AutoMigrate for each model
	if err := DB.AutoMigrate(
		&model.User{},
		&model.UserDetail{},
		&model.UserDocument{},
		&model.Timezone{},
		&model.Country{},
		&model.Store{},
		&model.StoreAmenity{},
		&model.StorageType{},
		&model.StorageSize{},
		&model.StorageUnit{},
		&model.StorageService{},
		&model.UnitService{},
		&model.StorageUnitRecord{},
		&model.Booking{},
		&model.PaymentGateway{},
		&model.PaymentTransactionLog{},
		&model.PaymentTransaction{},
	); err != nil {
		return fmt.Errorf("failed to auto-migrate: %w", err)
	}

	return nil
}
