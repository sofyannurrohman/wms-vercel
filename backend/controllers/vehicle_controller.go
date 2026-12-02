package controllers

import (
	"net/http"
	"strings"
	"time"

	"trading-barang-vercel/backend/db"
	"trading-barang-vercel/backend/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type VehicleInput struct {
	PlateNumber   string `json:"plate_number" binding:"required"`
	Name          string `json:"name" binding:"required"`
	Type          string `json:"type"`
	CapacityKg    int    `json:"capacity_kg"`
	DefaultDriver string `json:"default_driver"`
	DriverPhone   string `json:"driver_phone"`
	Status        string `json:"status"`
	STNKExpiry    string `json:"stnk_expiry"`
	KIRExpiry     string `json:"kir_expiry"`
	OdometerKm    int    `json:"odometer_km"`
	Notes         string `json:"notes"`
}

type MaintenanceLogInput struct {
	MaintenanceDate string  `json:"maintenance_date"`
	Category        string  `json:"category"`
	Description     string  `json:"description" binding:"required"`
	Cost            float64 `json:"cost"`
	OdometerKm      int     `json:"odometer_km"`
	Vendor          string  `json:"vendor"`
	NextServiceDate string  `json:"next_service_date"`
	SetVehicleState string  `json:"set_vehicle_status"` // optional: MAINTENANCE or AVAILABLE
}

func isValidVehicleStatus(status string) bool {
	switch status {
	case models.VehicleStatusAvailable,
		models.VehicleStatusOnDelivery,
		models.VehicleStatusMaintenance,
		models.VehicleStatusInactive:
		return true
	default:
		return false
	}
}

func isValidMaintenanceCategory(cat string) bool {
	switch cat {
	case "SERVIS_RUTIN", "PERBAIKAN", "PAJAK_STNK", "UJI_KIR", "BBM_TOL", "LAINNYA":
		return true
	default:
		return false
	}
}

// documentExpiryAlert returns "EXPIRED", "EXPIRING_SOON" (within 30 days), or "OK".
func documentExpiryAlert(expiry *time.Time, now time.Time) string {
	if expiry == nil {
		return "OK"
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	expDay := time.Date(expiry.Year(), expiry.Month(), expiry.Day(), 0, 0, 0, 0, time.UTC)
	diffDays := int(expDay.Sub(today).Hours() / 24)
	if diffDays < 0 {
		return "EXPIRED"
	}
	if diffDays <= 30 {
		return "EXPIRING_SOON"
	}
	return "OK"
}

func vehicleNeedsAttention(v models.Vehicle, now time.Time) bool {
	if v.Status == models.VehicleStatusMaintenance {
		return true
	}
	if documentExpiryAlert(v.STNKExpiry, now) != "OK" {
		return true
	}
	if documentExpiryAlert(v.KIRExpiry, now) != "OK" {
		return true
	}
	return false
}

// syncVehicleAvailability keeps a vehicle's status in sync with active IN_TRANSIT shipments.
func syncVehicleAvailability(tx *gorm.DB, vehicleID *uint) {
	if vehicleID == nil || *vehicleID == 0 {
		return
	}
	var vehicle models.Vehicle
	if err := tx.First(&vehicle, *vehicleID).Error; err != nil {
		return
	}
	// Do not override manual MAINTENANCE or INACTIVE status automatically
	if vehicle.Status == models.VehicleStatusMaintenance || vehicle.Status == models.VehicleStatusInactive {
		return
	}

	var activeCount int64
	tx.Model(&models.Shipment{}).
		Where("vehicle_id = ? AND status = ?", *vehicleID, models.ShipmentStatusInTransit).
		Count(&activeCount)

	targetStatus := models.VehicleStatusAvailable
	if activeCount > 0 {
		targetStatus = models.VehicleStatusOnDelivery
	}
	if vehicle.Status != targetStatus {
		tx.Model(&models.Vehicle{}).Where("id = ?", vehicle.ID).Update("status", targetStatus)
	}
}

func GetVehicles(c *gin.Context) {
	recordStatus := strings.TrimSpace(c.Query("status")) // active (default), trash, all
	availability := strings.TrimSpace(c.Query("availability"))
	search := strings.TrimSpace(c.Query("search"))

	query := db.DB.Order("created_at desc")
	if recordStatus == "trash" {
		query = query.Unscoped().Where("deleted_at IS NOT NULL")
	} else if recordStatus == "all" {
		query = query.Unscoped()
	}

	if availability != "" && availability != "ALL" {
		query = query.Where("status = ?", availability)
	}

	if search != "" {
		like := "%" + search + "%"
		query = query.Where(
			"plate_number ILIKE ? OR name ILIKE ? OR default_driver ILIKE ? OR type ILIKE ?",
			like, like, like, like,
		)
	}

	var vehicles []models.Vehicle
	if err := query.Find(&vehicles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat data kendaraan"})
		return
	}

	// Summary across all active vehicles
	var activeVehicles []models.Vehicle
	db.DB.Find(&activeVehicles)

	now := time.Now()
	summary := map[string]int64{
		"total":       int64(len(activeVehicles)),
		"available":   0,
		"on_delivery": 0,
		"maintenance": 0,
		"inactive":    0,
		"attention":   0,
	}
	for _, v := range activeVehicles {
		switch v.Status {
		case models.VehicleStatusAvailable:
			summary["available"]++
		case models.VehicleStatusOnDelivery:
			summary["on_delivery"]++
		case models.VehicleStatusMaintenance:
			summary["maintenance"]++
		case models.VehicleStatusInactive:
			summary["inactive"]++
		}
		if vehicleNeedsAttention(v, now) {
			summary["attention"]++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"vehicles": vehicles,
		"summary":  summary,
	})
}

func GetVehicleDetail(c *gin.Context) {
	id := c.Param("id")
	var vehicle models.Vehicle
	if err := db.DB.Unscoped().
		Preload("MaintenanceLogs", func(d *gorm.DB) *gorm.DB {
			return d.Order("maintenance_date desc, created_at desc")
		}).
		First(&vehicle, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Kendaraan tidak ditemukan"})
		return
	}

	var shipments []models.Shipment
	db.DB.Where("vehicle_id = ?", vehicle.ID).
		Preload("Items").
		Order("created_at desc").
		Limit(30).
		Find(&shipments)

	var totalCost float64
	for _, m := range vehicle.MaintenanceLogs {
		totalCost += m.Cost
	}

	c.JSON(http.StatusOK, gin.H{
		"vehicle":                vehicle,
		"shipments":              shipments,
		"total_maintenance_cost": totalCost,
	})
}

func CreateVehicle(c *gin.Context) {
	var input VehicleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	plate := strings.ToUpper(strings.TrimSpace(input.PlateNumber))
	status := strings.ToUpper(strings.TrimSpace(input.Status))
	if status == "" {
		status = models.VehicleStatusAvailable
	}
	if !isValidVehicleStatus(status) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status kendaraan tidak valid"})
		return
	}

	vType := strings.TrimSpace(input.Type)
	if vType == "" {
		vType = "Pickup"
	}

	vehicle := models.Vehicle{
		PlateNumber:   plate,
		Name:          strings.TrimSpace(input.Name),
		Type:          vType,
		CapacityKg:    input.CapacityKg,
		DefaultDriver: strings.TrimSpace(input.DefaultDriver),
		DriverPhone:   strings.TrimSpace(input.DriverPhone),
		Status:        status,
		STNKExpiry:    parseOptionalDate(input.STNKExpiry),
		KIRExpiry:     parseOptionalDate(input.KIRExpiry),
		OdometerKm:    input.OdometerKm,
		Notes:         strings.TrimSpace(input.Notes),
	}

	if err := db.DB.Create(&vehicle).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menambah kendaraan (pastikan plat nomor belum terdaftar)"})
		return
	}

	c.JSON(http.StatusCreated, vehicle)
}

func UpdateVehicle(c *gin.Context) {
	id := c.Param("id")
	var vehicle models.Vehicle
	if err := db.DB.First(&vehicle, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Kendaraan tidak ditemukan"})
		return
	}

	var input VehicleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := strings.ToUpper(strings.TrimSpace(input.Status))
	if status == "" {
		status = vehicle.Status
	}
	if !isValidVehicleStatus(status) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status kendaraan tidak valid"})
		return
	}

	vehicle.PlateNumber = strings.ToUpper(strings.TrimSpace(input.PlateNumber))
	vehicle.Name = strings.TrimSpace(input.Name)
	if vType := strings.TrimSpace(input.Type); vType != "" {
		vehicle.Type = vType
	}
	vehicle.CapacityKg = input.CapacityKg
	vehicle.DefaultDriver = strings.TrimSpace(input.DefaultDriver)
	vehicle.DriverPhone = strings.TrimSpace(input.DriverPhone)
	vehicle.Status = status
	vehicle.STNKExpiry = parseOptionalDate(input.STNKExpiry)
	vehicle.KIRExpiry = parseOptionalDate(input.KIRExpiry)
	vehicle.OdometerKm = input.OdometerKm
	vehicle.Notes = strings.TrimSpace(input.Notes)

	if err := db.DB.Save(&vehicle).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data kendaraan (pastikan plat nomor unik)"})
		return
	}

	c.JSON(http.StatusOK, vehicle)
}

func DeleteVehicle(c *gin.Context) {
	id := c.Param("id")
	var vehicle models.Vehicle
	if err := db.DB.First(&vehicle, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Kendaraan tidak ditemukan"})
		return
	}

	if vehicle.Status == models.VehicleStatusOnDelivery {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Kendaraan sedang dalam pengiriman (ON_DELIVERY) dan tidak dapat diarsipkan"})
		return
	}

	if err := db.DB.Delete(&vehicle).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengarsipkan kendaraan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Kendaraan berhasil diarsipkan"})
}

func RestoreVehicle(c *gin.Context) {
	id := c.Param("id")
	var vehicle models.Vehicle
	if err := db.DB.Unscoped().First(&vehicle, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Kendaraan tidak ditemukan"})
		return
	}
	if !vehicle.DeletedAt.Valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Kendaraan masih aktif"})
		return
	}

	var count int64
	db.DB.Model(&models.Vehicle{}).Where("plate_number = ?", vehicle.PlateNumber).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tidak dapat memulihkan kendaraan: plat nomor sudah digunakan kendaraan aktif lain"})
		return
	}

	if err := db.DB.Unscoped().Model(&vehicle).Update("deleted_at", nil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memulihkan kendaraan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Kendaraan berhasil dipulihkan", "vehicle": vehicle})
}

func AddVehicleMaintenance(c *gin.Context) {
	id := c.Param("id")
	var vehicle models.Vehicle
	if err := db.DB.First(&vehicle, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Kendaraan tidak ditemukan"})
		return
	}

	var input MaintenanceLogInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category := strings.ToUpper(strings.TrimSpace(input.Category))
	if category == "" {
		category = "SERVIS_RUTIN"
	}
	if !isValidMaintenanceCategory(category) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Kategori perawatan tidak valid"})
		return
	}

	mDate := time.Now()
	if parsed := parseOptionalDate(input.MaintenanceDate); parsed != nil {
		mDate = *parsed
	}

	tx := db.DB.Begin()

	logItem := models.VehicleMaintenanceLog{
		VehicleID:       vehicle.ID,
		MaintenanceDate: mDate,
		Category:        category,
		Description:     strings.TrimSpace(input.Description),
		Cost:            input.Cost,
		OdometerKm:      input.OdometerKm,
		Vendor:          strings.TrimSpace(input.Vendor),
		NextServiceDate: parseOptionalDate(input.NextServiceDate),
		RecordedBy:      currentUsername(c),
	}

	if err := tx.Create(&logItem).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat log perawatan kendaraan"})
		return
	}

	updates := map[string]interface{}{}
	if input.OdometerKm > vehicle.OdometerKm {
		updates["odometer_km"] = input.OdometerKm
	}
	if desired := strings.ToUpper(strings.TrimSpace(input.SetVehicleState)); desired != "" && isValidVehicleStatus(desired) {
		updates["status"] = desired
	}
	if len(updates) > 0 {
		if err := tx.Model(&models.Vehicle{}).Where("id = ?", vehicle.ID).Updates(updates).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui status/odometer kendaraan"})
			return
		}
	}

	tx.Commit()
	c.JSON(http.StatusCreated, gin.H{
		"message": "Log perawatan kendaraan berhasil dicatat",
		"log":     logItem,
	})
}
