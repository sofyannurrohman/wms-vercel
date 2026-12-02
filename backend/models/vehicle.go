package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	VehicleStatusAvailable   = "AVAILABLE"
	VehicleStatusOnDelivery  = "ON_DELIVERY"
	VehicleStatusMaintenance = "MAINTENANCE"
	VehicleStatusInactive    = "INACTIVE"
)

type Vehicle struct {
	gorm.Model
	PlateNumber     string                  `gorm:"uniqueIndex;not null" json:"plate_number"`
	Name            string                  `gorm:"not null" json:"name"`
	Type            string                  `gorm:"default:'Pickup'" json:"type"`
	CapacityKg      int                     `gorm:"default:0" json:"capacity_kg"`
	DefaultDriver   string                  `json:"default_driver"`
	DriverPhone     string                  `json:"driver_phone"`
	Status          string                  `gorm:"default:'AVAILABLE';not null" json:"status"`
	STNKExpiry      *time.Time              `json:"stnk_expiry"`
	KIRExpiry       *time.Time              `json:"kir_expiry"`
	OdometerKm      int                     `gorm:"default:0" json:"odometer_km"`
	Notes           string                  `json:"notes"`
	MaintenanceLogs []VehicleMaintenanceLog `gorm:"foreignKey:VehicleID" json:"maintenance_logs,omitempty"`
}

type VehicleMaintenanceLog struct {
	gorm.Model
	VehicleID       uint       `gorm:"not null;index" json:"vehicle_id"`
	MaintenanceDate time.Time  `gorm:"not null" json:"maintenance_date"`
	Category        string     `gorm:"not null;default:'SERVIS_RUTIN'" json:"category"` // SERVIS_RUTIN, PERBAIKAN, PAJAK_STNK, UJI_KIR, BBM_TOL, LAINNYA
	Description     string     `gorm:"not null" json:"description"`
	Cost            float64    `gorm:"default:0" json:"cost"`
	OdometerKm      int        `gorm:"default:0" json:"odometer_km"`
	Vendor          string     `json:"vendor"`
	NextServiceDate *time.Time `json:"next_service_date"`
	RecordedBy      string     `json:"recorded_by"`
}
