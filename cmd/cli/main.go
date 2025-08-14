package main

import (
	"flag"
	"log"
	"os"
	"worldstore-api/internal/infrastructure/database"
)

func main() {
	// Create flags
	seedFlag := flag.Bool("seed", false, "Seed the database with sample data")
	migrateFlag := flag.Bool("migrate", false, "Migrate the database")
	flag.Parse() // Parse the flags once

	// Run seeder or migrator if flags are set
	if *seedFlag {
		runSeeder()
		os.Exit(0) // Exit after seeding
	}
	if *migrateFlag {
		runMigrater()
		os.Exit(0) // Exit after migration
	}
}

func runSeeder() {
	database.Seed()
	log.Println("Database seeding completed successfully.")
}

func runMigrater() {
	database.Migration()
	log.Println("Database migration completed successfully.")
}
