package db

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"trading-barang-vercel/backend/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB       *gorm.DB
	initOnce sync.Once
)

func InitDB() {
	initOnce.Do(func() {
		dsn, isPooledURL := resolveDSN()

		pgConfig := postgres.Config{
			DSN:                  dsn,
			PreferSimpleProtocol: isPooledURL,
		}

		var err error
		DB, err = gorm.Open(postgres.New(pgConfig), &gorm.Config{})
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}

		// Serverless-friendly connection pool settings (important for Neon / PgBouncer)
		if sqlDB, err := DB.DB(); err == nil {
			sqlDB.SetMaxIdleConns(2)
			sqlDB.SetMaxOpenConns(5)
			sqlDB.SetConnMaxLifetime(5 * time.Minute)
		}

		// Auto-migrate unless explicitly disabled via AUTO_MIGRATE=false
		if !strings.EqualFold(os.Getenv("AUTO_MIGRATE"), "false") {
			err = DB.AutoMigrate(
				&models.User{},
				&models.Product{},
				&models.Partner{},
				&models.CompanyProfile{},
				&models.InventoryTransaction{},
				&models.Invoice{},
				&models.InvoiceItem{},
				&models.Shipment{},
				&models.ShipmentItem{},
				&models.ShipmentTrackingLog{},
				&models.ShipmentReturnLog{},
				&models.Vehicle{},
				&models.VehicleMaintenanceLog{},
			)
			if err != nil {
				log.Fatalf("Failed to migrate database: %v", err)
			}

			// Ensure CompanyProfile uses UD DUO SRIKANDI if old demo names exist
			DB.Model(&models.CompanyProfile{}).Where("name ILIKE ?", "%trading%").Updates(map[string]interface{}{
				"name":      "UD DUO SRIKANDI",
				"email":     "kontak@duosrikandi.com",
				"bank_info": "BCA: 8870-123-456 a/n UD DUO SRIKANDI\nBRI: 0123-01-000456-50-1 a/n UD DUO SRIKANDI",
			})
		}
	})
}

func resolveDSN() (string, bool) {
	if databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL")); databaseURL != "" {
		return databaseURL, true
	}
	if postgresURL := strings.TrimSpace(os.Getenv("POSTGRES_URL")); postgresURL != "" {
		return postgresURL, true
	}

	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")
	sslMode := os.Getenv("DB_SSLMODE")
	if sslMode == "" {
		sslMode = "disable"
	}

	if host != "" && user != "" && password != "" && dbname != "" && port != "" {
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
			host, user, password, dbname, port, sslMode,
		)
		return dsn, false
	}

	// Fallback for local development without Docker/Vercel
	return "host=localhost user=postgres password=postgres dbname=postgres port=5432 sslmode=disable TimeZone=UTC", false
}
