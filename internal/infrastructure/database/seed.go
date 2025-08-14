package database

import (
	"log"
	"time"
	"worldstore-api/internal/constant"
	"worldstore-api/internal/domain/model"

	"gorm.io/gorm"
)

func Seed() {
	DB, err := Connect()
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}

	seedTimezones(DB)
	seedCountries(DB)
	seedStoreAmentities(DB)
	seedStorageTypes(DB)
	seedStores(DB)
	seedStorageAmentities(DB)
	seedStorageSizes(DB)
	seedStorageUnits(DB)
	seedStorageService(DB)
	seedPaymentGateway(DB)
	log.Println("Seed operation succeed.")
}

func seedTable(tableName string, model interface{}, data interface{}, db *gorm.DB) {
	var count int64
	if err := db.Model(model).Count(&count).Error; err != nil {
		log.Printf("Error counting %s: %v", tableName, err)
		return
	}

	if count > 0 {
		log.Printf("%s already seeded, skipping.", tableName)
		return
	}

	if err := db.Create(data).Error; err != nil {
		log.Printf("Error seeding %s: %v", tableName, err)
	} else {
		log.Printf("%s seeded successfully.", tableName)
	}
}

func seedPaymentGateway(db *gorm.DB) {
	paymentGateway := []model.PaymentGateway{
		{Name: "Stripe", UniqueName: constant.Stripe, TaxRatePercentage: "5", HostUrl: "UTC", Active: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	seedTable("payment_gateways", &model.PaymentGateway{}, paymentGateway, db)
}

func seedTimezones(db *gorm.DB) {
	timezones := []model.Timezone{
		{TimezoneName: "UTC", GMTOffset: "00:00", GMTAbbreviation: "UTC", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{TimezoneName: "GMT", GMTOffset: "00:00", GMTAbbreviation: "GMT", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{TimezoneName: "PST", GMTOffset: "-08:00", GMTAbbreviation: "PST", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{TimezoneName: "EST", GMTOffset: "-05:00", GMTAbbreviation: "EST", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	seedTable("timezones", &model.Timezone{}, timezones, db)
}

func seedCountries(db *gorm.DB) {
	countries := []model.Country{
		{CountryName: "United States", CountryCode: "US", PhoneCode: "+1", TimezoneId: 3, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{CountryName: "Canada", CountryCode: "CA", PhoneCode: "+1", TimezoneId: 3, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{CountryName: "United Kingdom", CountryCode: "GB", PhoneCode: "+44", TimezoneId: 2, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{CountryName: "Australia", CountryCode: "AU", PhoneCode: "+61", TimezoneId: 4, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	seedTable("countries", &model.Country{}, countries, db)
}

func seedStores(db *gorm.DB) {
	stores := []model.Store{
		{
			Name:           "Downtown Workspace",
			Slug:           "downtown-workspace",
			Description:    "A vibrant co-working space in the heart of downtown.",
			ImageUrls:      `["https://images.unsplash.com/photo-1481437156560-3205f6a55735?q=80&w=3295&auto=format&fit=crop&ixlib=rb-4.0.3&ixid=M3wxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8fA%3D%3D", "https://images.unsplash.com/photo-1481437156560-3205f6a55735?q=80&w=3295&auto=format&fit=crop&ixlib=rb-4.0.3&ixid=M3wxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8fA%3D%3D"]`,
			CoverImgUrl:    "https://images.unsplash.com/photo-1603347201544-a4fba96efa04?q=80&w=3434&auto=format&fit=crop&ixlib=rb-4.0.3&ixid=M3wxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8fA%3D%3D",
			Address:        "123 Main Street, Downtown City",
			Phone:          "+1 555-123-4567",
			Email:          "contact@downtownworkspace.com",
			TransportInfo:  "Accessible by subway, bus, and bike.",
			LocationIframe: `<iframe src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d23931759.25052346!2d116.60766858390596!3d-22.463429114444512!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x2b2bfd076787c5df%3A0x538267a1955b1352!2sAustralia!5e0!3m2!1sen!2sth!4v1738243896230!5m2!1sen!2sth"  allowfullscreen="" loading="lazy" referrerpolicy="no-referrer-when-downgrade"></iframe>`,
			AccessHours:    `{"mon - fri": {"hour": "09:00 am - 17:00 pm"}, "sat": {"hour": "09:00 am - 12:00 pm"}, "Sun & Public holidays": {"hour": "closed"}}`,
			CountryId:      1, // Assuming country with ID 1 exists
			DelFlag:        false,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
		{
			Name:           "Tech Hub",
			Slug:           "tech-hub",
			Description:    "A modern space for tech enthusiasts.",
			ImageUrls:      `["https://images.unsplash.com/photo-1481437156560-3205f6a55735?q=80&w=3295&auto=format&fit=crop&ixlib=rb-4.0.3&ixid=M3wxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8fA%3D%3D", "https://images.unsplash.com/photo-1481437156560-3205f6a55735?q=80&w=3295&auto=format&fit=crop&ixlib=rb-4.0.3&ixid=M3wxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8fA%3D%3D"]`,
			CoverImgUrl:    "https://images.unsplash.com/photo-1603347201544-a4fba96efa04?q=80&w=3434&auto=format&fit=crop&ixlib=rb-4.0.3&ixid=M3wxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8fA%3D%3D",
			Address:        "123 Main Street, Downtown City",
			Phone:          "+1 555-123-4567",
			Email:          "contact@downtownworkspace.com",
			TransportInfo:  "Accessible by subway, bus, and bike.",
			LocationIframe: `<iframe src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d23931759.25052346!2d116.60766858390596!3d-22.463429114444512!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x2b2bfd076787c5df%3A0x538267a1955b1352!2sAustralia!5e0!3m2!1sen!2sth!4v1738243896230!5m2!1sen!2sth"  allowfullscreen="" loading="lazy" referrerpolicy="no-referrer-when-downgrade"></iframe>`,
			AccessHours:    `{"mon - fri": {"hour": "09:00 am - 17:00 pm"}, "sat": {"hour": "09:00 am - 12:00 pm"}, "Sun & Public holidays": {"hour": "closed"}}`,
			CountryId:      2, // Assuming country with ID 2 exists
			DelFlag:        false,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
	}

	seedTable("stores", &model.Store{}, stores, db)
}

func seedStoreAmentities(db *gorm.DB) {
	storeAmentities := []model.StoreAmenity{
		{Name: "Free Wi-Fi", Description: "High-speed internet access", ImageUrl: "https://example.com/wifi.jpg", DelFlag: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Name: "Parking", Description: "Ample parking space available", ImageUrl: "https://example.com/parking.jpg", DelFlag: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	seedTable("store_amentities", &model.StoreAmenity{}, storeAmentities, db)
}

func seedStorageSizes(db *gorm.DB) {
	five := 5
	ten := 10
	sixty := 60
	storageSizes := []model.StorageSize{
		{Name: "Small", Description: "5x5 feet unit", MinSize: &five, MaxSize: &ten, ImageUrl: "https://example.com/small.jpg", DelFlag: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Name: "Medium", Description: "10x10 feet unit", MinSize: &five, MaxSize: &ten, ImageUrl: "https://example.com/medium.jpg", DelFlag: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Name: "Large", Description: "60x60 feet unit", MinSize: &ten, MaxSize: &sixty, ImageUrl: "https://example.com/medium.jpg", DelFlag: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	seedTable("storage_sizes", &model.StorageSize{}, storageSizes, db)
}

func seedStorageTypes(db *gorm.DB) {
	storageTypes := []model.StorageType{
		{Name: "Business Storage", Description: "Temperature-controlled units", ImageUrl: "https://example.com/climate.jpg", DelFlag: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Name: "Self Storage", Description: "Convenient drive-up access", ImageUrl: "https://example.com/driveup.jpg", DelFlag: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Name: "Aircon Storage", Description: "Convenient drive-up access", ImageUrl: "https://example.com/driveup.jpg", DelFlag: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	seedTable("storage_types", &model.StorageType{}, storageTypes, db)
}

func seedStorageAmentities(db *gorm.DB) {
	storageAmentities := []model.StorageAmenity{
		{Name: "24/7 Surveillance", Description: "Constant monitoring for safety", ImageUrl: "https://example.com/cctv.jpg", DelFlag: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{Name: "Elevator Access", Description: "Convenient access via elevators", ImageUrl: "https://example.com/elevator.jpg", DelFlag: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	seedTable("storage_amentities", &model.StorageAmenity{}, storageAmentities, db)
}

func seedStorageUnits(db *gorm.DB) {
	storageUnits := []model.StorageUnit{
		{
			Name:            "Unit A1",
			Description:     "Spacious unit for household storage",
			Size:            nil,
			Price:           120.00,
			Quntity:         10,
			Occupied:        3,
			StoreId:         1, // Assuming store with ID 1 exists
			StorageTypeId:   1, // Assuming storage type with ID 1 exists
			StorageSizeId:   1, // Assuming storage size with ID 1 exists
			StorageAmentity: nil,
			DelFlag:         false,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		},
		{
			Name:            "Unit B2",
			Description:     "Perfect for business inventory",
			Size:            nil,
			Price:           250.00,
			Quntity:         5,
			Occupied:        1,
			StoreId:         2, // Assuming store with ID 2 exists
			StorageTypeId:   2, // Assuming storage type with ID 2 exists
			StorageSizeId:   2, // Assuming storage size with ID 2 exists
			StorageAmentity: nil,
			DelFlag:         false,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		},
	}

	seedTable("storage_units", &model.StorageUnit{}, storageUnits, db)
}

func seedStorageService(db *gorm.DB) {
	storageService := []model.StorageService{
		{Name: "Admin service", Price: 10.00, ServiceCode: "001", Description: "Service fee of admin service"},
		{Name: "Security service", Price: 5.00, ServiceCode: "002", Description: "Service fee of security service"},
	}

	seedTable("storage_services", &model.StorageService{}, storageService, db)
}
