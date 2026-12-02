package controllers

import (
	"testing"
	"time"

	"trading-barang-vercel/backend/models"
)

func TestIsValidVehicleStatus(t *testing.T) {
	for _, valid := range []string{"AVAILABLE", "ON_DELIVERY", "MAINTENANCE", "INACTIVE"} {
		if !isValidVehicleStatus(valid) {
			t.Errorf("expected %s to be valid", valid)
		}
	}
	if isValidVehicleStatus("BROKEN") {
		t.Error("expected BROKEN to be invalid")
	}
}

func TestDocumentExpiryAlert(t *testing.T) {
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

	expired := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	if got := documentExpiryAlert(&expired, now); got != "EXPIRED" {
		t.Fatalf("expected EXPIRED, got %s", got)
	}

	soon := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	if got := documentExpiryAlert(&soon, now); got != "EXPIRING_SOON" {
		t.Fatalf("expected EXPIRING_SOON, got %s", got)
	}

	safe := time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC)
	if got := documentExpiryAlert(&safe, now); got != "OK" {
		t.Fatalf("expected OK, got %s", got)
	}

	if got := documentExpiryAlert(nil, now); got != "OK" {
		t.Fatalf("expected OK for nil expiry, got %s", got)
	}
}

func TestVehicleNeedsAttention(t *testing.T) {
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	soon := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	safe := time.Date(2027, 8, 1, 0, 0, 0, 0, time.UTC)

	v1 := models.Vehicle{Status: models.VehicleStatusMaintenance}
	if !vehicleNeedsAttention(v1, now) {
		t.Error("MAINTENANCE vehicle should need attention")
	}

	v2 := models.Vehicle{Status: models.VehicleStatusAvailable, STNKExpiry: &soon}
	if !vehicleNeedsAttention(v2, now) {
		t.Error("vehicle with STNK expiring within 30 days should need attention")
	}

	v3 := models.Vehicle{Status: models.VehicleStatusAvailable, STNKExpiry: &safe, KIRExpiry: &safe}
	if vehicleNeedsAttention(v3, now) {
		t.Error("healthy vehicle with future STNK/KIR should not need attention")
	}
}
