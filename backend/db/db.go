package db

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"trading-barang-vercel/backend/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB      *gorm.DB
	dbMu    sync.Mutex
	dbReady bool
)

// InitDB initializes the database connection and logs fatally on failure.
// Prefer EnsureDB in serverless handlers so errors can be surfaced as HTTP 503.
func InitDB() {
	if err := EnsureDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
}

// EnsureDB initializes the database connection once and allows retries if a previous attempt failed.
func EnsureDB() error {
	dbMu.Lock()
	defer dbMu.Unlock()

	if dbReady && DB != nil {
		return nil
	}

	dsn, isPooledURL := resolveDSN()

	pgConfig := postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: isPooledURL,
	}

	conn, err := gorm.Open(postgres.New(pgConfig), &gorm.Config{
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Serverless-friendly connection pool settings (important for Neon / PgBouncer)
	if sqlDB, err := conn.DB(); err == nil {
		sqlDB.SetMaxIdleConns(2)
		sqlDB.SetMaxOpenConns(5)
		sqlDB.SetConnMaxLifetime(5 * time.Minute)
	}

	if shouldRunAutoMigrate(conn) {
		if err := conn.AutoMigrate(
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
		); err != nil {
			return fmt.Errorf("failed to migrate database: %w", err)
		}

		// Ensure CompanyProfile uses UD DUO SRIKANDI if old demo names exist
		conn.Model(&models.CompanyProfile{}).Where("name ILIKE ?", "%trading%").Updates(map[string]interface{}{
			"name":      "UD DUO SRIKANDI",
			"email":     "kontak@duosrikandi.com",
			"bank_info": "BCA: 8870-123-456 a/n UD DUO SRIKANDI\nBRI: 0123-01-000456-50-1 a/n UD DUO SRIKANDI",
		})
	}

	DB = conn
	dbReady = true
	return nil
}

func shouldRunAutoMigrate(conn *gorm.DB) bool {
	autoMigrate := strings.TrimSpace(os.Getenv("AUTO_MIGRATE"))
	if strings.EqualFold(autoMigrate, "false") {
		return false
	}
	if strings.EqualFold(autoMigrate, "true") {
		return true
	}
	// When AUTO_MIGRATE is unset, skip heavy 13-model AutoMigrate if core tables already exist.
	return !schemaReady(conn)
}

func schemaReady(conn *gorm.DB) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var ready bool
	err := conn.WithContext(ctx).Raw(
		`SELECT to_regclass('users') IS NOT NULL
			AND to_regclass('vehicle_maintenance_logs') IS NOT NULL
			AND EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_schema = CURRENT_SCHEMA()
				  AND table_name = 'shipment_items'
				  AND column_name = 'quantity_invoiced'
			)`,
	).Scan(&ready).Error
	return err == nil && ready
}

func resolveDSN() (string, bool) {
	if databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL")); databaseURL != "" {
		return appendConnectTimeout(databaseURL, 10), true
	}
	if postgresURL := strings.TrimSpace(os.Getenv("POSTGRES_URL")); postgresURL != "" {
		return appendConnectTimeout(postgresURL, 10), true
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
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC connect_timeout=10",
			host, user, password, dbname, port, sslMode,
		)
		return dsn, false
	}

	// Fallback for local development without Docker/Vercel
	return "host=localhost user=postgres password=postgres dbname=postgres port=5432 sslmode=disable TimeZone=UTC connect_timeout=10", false
}

func appendConnectTimeout(dsn string, seconds int) string {
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme == "" {
		if !strings.Contains(dsn, "connect_timeout=") {
			return dsn + " connect_timeout=" + strconv.Itoa(seconds)
		}
		return dsn
	}
	q := u.Query()
	if q.Get("connect_timeout") == "" {
		q.Set("connect_timeout", strconv.Itoa(seconds))
		u.RawQuery = q.Encode()
	}
	return u.String()
}
