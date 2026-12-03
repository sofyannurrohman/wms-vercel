package controllers

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"trading-barang-vercel/backend/db"
	"trading-barang-vercel/backend/models"
	"trading-barang-vercel/backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- DTOs ---

type ShipmentItemInput struct {
	ProductID    uint   `json:"product_id" binding:"required"`
	QuantitySent int    `json:"quantity_sent" binding:"required,gt=0"`
	Notes        string `json:"notes"`
}

type CreateShipmentInput struct {
	InvoiceID          *uint               `json:"invoice_id"`
	PartnerID          *uint               `json:"partner_id"`
	VehicleID          *uint               `json:"vehicle_id"`
	RecipientName      string              `json:"recipient_name"`
	RecipientPhone     string              `json:"recipient_phone"`
	DestinationAddress string              `json:"destination_address"`
	CourierName        string              `json:"courier_name"`
	DriverName         string              `json:"driver_name"`
	VehicleNumber      string              `json:"vehicle_number"`
	TrackingCode       string              `json:"tracking_code"`
	InitialStatus      string              `json:"initial_status"` // PREPARING (default) or IN_TRANSIT
	DeductStock        *bool               `json:"deduct_stock"`   // default: true if standalone, false if linked to invoice
	EstimatedArrival   string              `json:"estimated_arrival"`
	Location           string              `json:"location"`
	Notes              string              `json:"notes"`
	Items              []ShipmentItemInput `json:"items" binding:"required,min=1"`
}

type AddTrackingInput struct {
	Status           string `json:"status" binding:"required"`
	Location         string `json:"location"`
	Description      string `json:"description"`
	ProofImageURL    string `json:"proof_image_url"`
	VehicleID        *uint  `json:"vehicle_id"`
	CourierName      string `json:"courier_name"`
	DriverName       string `json:"driver_name"`
	VehicleNumber    string `json:"vehicle_number"`
	TrackingCode     string `json:"tracking_code"`
	EstimatedArrival string `json:"estimated_arrival"`
}

type ReturnShipmentItemInput struct {
	ShipmentItemID uint   `json:"shipment_item_id" binding:"required"`
	Quantity       int    `json:"quantity" binding:"required,gt=0"`
	Condition      string `json:"condition"` // GOOD (default) or DAMAGED
	Restock        *bool  `json:"restock"`   // default: true if GOOD, false if DAMAGED
	Reason         string `json:"reason"`
}

type ReturnShipmentInput struct {
	Location string                    `json:"location"`
	Notes    string                    `json:"notes"`
	Items    []ReturnShipmentItemInput `json:"items" binding:"required,min=1"`
}

type ShipmentInvoiceItemInput struct {
	ShipmentItemID uint    `json:"shipment_item_id" binding:"required"`
	Quantity       int     `json:"quantity" binding:"required,gt=0"`
	UnitPrice      float64 `json:"unit_price" binding:"required,gt=0"`
}

type CreateShipmentInvoiceInput struct {
	PartnerID    uint                       `json:"partner_id"`
	Items        []ShipmentInvoiceItemInput `json:"items" binding:"required,min=1"`
	ShippingCost float64                    `json:"shipping_cost"`
	Discount     float64                    `json:"discount"`
	IsTaxable    *bool                      `json:"is_taxable"`
	Status       string                     `json:"status"` // UNPAID (default) or PAID
	Notes        string                     `json:"notes"`
}

// --- Pure Domain Helpers (tested in shipment_controller_test.go) ---

func isValidShipmentStatus(status string) bool {
	switch status {
	case models.ShipmentStatusPreparing,
		models.ShipmentStatusInTransit,
		models.ShipmentStatusDelivered,
		models.ShipmentStatusPartialReturn,
		models.ShipmentStatusReturned,
		models.ShipmentStatusCancelled:
		return true
	default:
		return false
	}
}

func canTransitionShipmentStatus(current, next string) bool {
	if !isValidShipmentStatus(next) {
		return false
	}
	if current == models.ShipmentStatusCancelled {
		return false
	}
	// Allow logging same status for location updates while in transit or preparing
	if current == next && (current == models.ShipmentStatusPreparing || current == models.ShipmentStatusInTransit || current == models.ShipmentStatusDelivered) {
		return true
	}
	switch current {
	case models.ShipmentStatusPreparing:
		return next == models.ShipmentStatusInTransit || next == models.ShipmentStatusDelivered || next == models.ShipmentStatusCancelled
	case models.ShipmentStatusInTransit:
		return next == models.ShipmentStatusDelivered || next == models.ShipmentStatusPartialReturn || next == models.ShipmentStatusReturned
	case models.ShipmentStatusDelivered:
		return next == models.ShipmentStatusPartialReturn || next == models.ShipmentStatusReturned
	case models.ShipmentStatusPartialReturn:
		return next == models.ShipmentStatusReturned || next == models.ShipmentStatusDelivered
	default:
		return false
	}
}

func availableInShipment(it models.ShipmentItem) int {
	rem := it.QuantitySent - it.QuantityReturned - it.QuantityInvoiced
	if rem < 0 {
		return 0
	}
	return rem
}

func computeReturnStatus(items []models.ShipmentItem) string {
	totalSent := 0
	totalReturned := 0
	totalInvoiced := 0
	for _, it := range items {
		totalSent += it.QuantitySent
		totalReturned += it.QuantityReturned
		totalInvoiced += it.QuantityInvoiced
	}
	if totalReturned <= 0 {
		return models.ShipmentStatusDelivered
	}
	if totalReturned+totalInvoiced >= totalSent {
		return models.ShipmentStatusReturned
	}
	return models.ShipmentStatusPartialReturn
}

func defaultDeductStock(invoiceID *uint, explicit *bool) bool {
	if explicit != nil {
		return *explicit
	}
	// If linked to an invoice, CreateInvoice already deducted stock
	return invoiceID == nil || *invoiceID == 0
}

func parseOptionalDate(raw string) *time.Time {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	layouts := []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02"}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			return &parsed
		}
	}
	return nil
}

func currentUsername(c *gin.Context) string {
	userID, exists := c.Get("userID")
	if !exists {
		return "system"
	}
	var user models.User
	if err := db.DB.Select("username").First(&user, userID).Error; err == nil && user.Username != "" {
		return user.Username
	}
	return fmt.Sprintf("user#%v", userID)
}

func generateShipmentNumber() string {
	short := strings.ToUpper(uuid.New().String()[:4])
	return fmt.Sprintf("SJ-%s-%s", time.Now().Format("20060102"), short)
}

func generateTrackingCode() string {
	short := strings.ToUpper(uuid.New().String()[:8])
	return fmt.Sprintf("TRK-%s", short)
}

// --- Handlers ---

func GetShipments(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	search := strings.TrimSpace(c.Query("search"))

	query := db.DB.
		Preload("Partner").
		Preload("Invoice").
		Preload("Vehicle").
		Preload("Items").
		Preload("Items.Product").
		Preload("TrackingLogs", func(d *gorm.DB) *gorm.DB {
			return d.Order("created_at desc")
		}).
		Order("created_at desc")

	if status != "" && status != "ALL" {
		if status == "RETURN_ANY" {
			query = query.Where("status IN ?", []string{models.ShipmentStatusPartialReturn, models.ShipmentStatusReturned})
		} else {
			query = query.Where("status = ?", status)
		}
	}

	if search != "" {
		like := "%" + search + "%"
		query = query.Where(
			"shipment_number ILIKE ? OR tracking_code ILIKE ? OR recipient_name ILIKE ? OR courier_name ILIKE ?",
			like, like, like, like,
		)
	}

	var shipments []models.Shipment
	if err := query.Find(&shipments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat data pengiriman"})
		return
	}

	// Summary counts across all active shipments
	type statusCount struct {
		Status string
		Count  int64
	}
	var counts []statusCount
	db.DB.Model(&models.Shipment{}).Select("status, count(*) as count").Group("status").Scan(&counts)

	summary := map[string]int64{
		"total":          0,
		"preparing":      0,
		"in_transit":     0,
		"delivered":      0,
		"partial_return": 0,
		"returned":       0,
		"cancelled":      0,
	}
	for _, row := range counts {
		summary["total"] += row.Count
		switch row.Status {
		case models.ShipmentStatusPreparing:
			summary["preparing"] = row.Count
		case models.ShipmentStatusInTransit:
			summary["in_transit"] = row.Count
		case models.ShipmentStatusDelivered:
			summary["delivered"] = row.Count
		case models.ShipmentStatusPartialReturn:
			summary["partial_return"] = row.Count
		case models.ShipmentStatusReturned:
			summary["returned"] = row.Count
		case models.ShipmentStatusCancelled:
			summary["cancelled"] = row.Count
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"shipments": shipments,
		"summary":   summary,
	})
}

func GetShipmentDetail(c *gin.Context) {
	id := c.Param("id")
	var shipment models.Shipment
	err := db.DB.
		Preload("Partner").
		Preload("Invoice").
		Preload("Vehicle").
		Preload("Items").
		Preload("Items.Product").
		Preload("TrackingLogs", func(d *gorm.DB) *gorm.DB {
			return d.Order("created_at desc")
		}).
		Preload("ReturnLogs", func(d *gorm.DB) *gorm.DB {
			return d.Order("created_at desc")
		}).
		Preload("ReturnLogs.Product").
		First(&shipment, id).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data pengiriman tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, shipment)
}

func CreateShipment(c *gin.Context) {
	var input CreateShipmentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	initialStatus := strings.ToUpper(strings.TrimSpace(input.InitialStatus))
	if initialStatus == "" {
		initialStatus = models.ShipmentStatusPreparing
	}
	if initialStatus != models.ShipmentStatusPreparing && initialStatus != models.ShipmentStatusInTransit {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status awal hanya boleh PREPARING atau IN_TRANSIT"})
		return
	}

	deductStock := defaultDeductStock(input.InvoiceID, input.DeductStock)
	shipmentNumber := generateShipmentNumber()
	trackingCode := strings.TrimSpace(input.TrackingCode)
	if trackingCode == "" {
		trackingCode = generateTrackingCode()
	}

	courierName := strings.TrimSpace(input.CourierName)
	if courierName == "" {
		courierName = "Armada Internal"
	}
	recipientName := strings.TrimSpace(input.RecipientName)
	if recipientName == "" {
		recipientName = "Sales Keliling / Kanvas"
	}
	input.RecipientName = recipientName

	actor := currentUsername(c)
	now := time.Now()
	var shippedAt *time.Time
	if initialStatus == models.ShipmentStatusInTransit {
		shippedAt = &now
	}

	tx := db.DB.Begin()

	// Validate optional invoice reference
	var invoiceID *uint
	if input.InvoiceID != nil && *input.InvoiceID > 0 {
		var inv models.Invoice
		if err := tx.First(&inv, *input.InvoiceID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "Faktur referensi tidak ditemukan"})
			return
		}
		invoiceID = &inv.ID
	}

	var partnerID *uint
	if input.PartnerID != nil && *input.PartnerID > 0 {
		var p models.Partner
		if err := tx.First(&p, *input.PartnerID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "Mitra penerima tidak ditemukan"})
			return
		}
		partnerID = &p.ID
	}

	driverName := strings.TrimSpace(input.DriverName)
	vehicleNumber := strings.TrimSpace(input.VehicleNumber)
	var vehicleID *uint
	if input.VehicleID != nil && *input.VehicleID > 0 {
		var v models.Vehicle
		if err := tx.First(&v, *input.VehicleID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "Kendaraan armada tidak ditemukan"})
			return
		}
		vehicleID = &v.ID
		if vehicleNumber == "" {
			vehicleNumber = v.PlateNumber
		}
		if driverName == "" {
			driverName = v.DefaultDriver
		}
		if strings.TrimSpace(input.CourierName) == "" {
			courierName = "Armada Internal"
		}
	}

	shipment := models.Shipment{
		ShipmentNumber:     shipmentNumber,
		TrackingCode:       trackingCode,
		InvoiceID:          invoiceID,
		PartnerID:          partnerID,
		VehicleID:          vehicleID,
		RecipientName:      strings.TrimSpace(input.RecipientName),
		RecipientPhone:     strings.TrimSpace(input.RecipientPhone),
		DestinationAddress: strings.TrimSpace(input.DestinationAddress),
		CourierName:        courierName,
		DriverName:         driverName,
		VehicleNumber:      vehicleNumber,
		Status:             initialStatus,
		DeductStock:        deductStock,
		ShippedAt:          shippedAt,
		EstimatedArrival:   parseOptionalDate(input.EstimatedArrival),
		Notes:              strings.TrimSpace(input.Notes),
		CreatedBy:          actor,
	}

	if err := tx.Create(&shipment).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal membuat pengiriman (pastikan kode tracking/resi unik)"})
		return
	}

	for _, itemInput := range input.Items {
		var product models.Product
		if err := tx.First(&product, itemInput.ProductID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Produk ID %d tidak ditemukan", itemInput.ProductID)})
			return
		}

		if deductStock {
			if product.CurrentStock < itemInput.QuantitySent {
				tx.Rollback()
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Stok produk '%s' tidak mencukupi (tersedia: %d, dikirim: %d)", product.Name, product.CurrentStock, itemInput.QuantitySent)})
				return
			}

			product.CurrentStock -= itemInput.QuantitySent
			if err := tx.Save(&product).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui stok produk"})
				return
			}

			invTx := models.InventoryTransaction{
				ProductID: product.ID,
				Type:      "SHIPMENT_OUT",
				Quantity:  -itemInput.QuantitySent,
				UnitPrice: product.AverageHPP,
				Reference: fmt.Sprintf("%s — Kirim ke %s", shipmentNumber, shipment.RecipientName),
			}
			if err := tx.Create(&invTx).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat mutasi keluar di kartu stok"})
				return
			}
		}

		sItem := models.ShipmentItem{
			ShipmentID:   shipment.ID,
			ProductID:    product.ID,
			QuantitySent: itemInput.QuantitySent,
			Notes:        strings.TrimSpace(itemInput.Notes),
		}
		if err := tx.Create(&sItem).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan item pengiriman"})
			return
		}
	}

	initialLocation := strings.TrimSpace(input.Location)
	if initialLocation == "" {
		initialLocation = "Gudang Utama"
	}
	initialDesc := "Surat jalan dibuat dan barang sedang disiapkan di gudang."
	if initialStatus == models.ShipmentStatusInTransit {
		initialDesc = fmt.Sprintf("Barang keluar gudang dan dalam pengiriman via %s.", courierName)
	}

	trackingLog := models.ShipmentTrackingLog{
		ShipmentID:  shipment.ID,
		Status:      initialStatus,
		Location:    initialLocation,
		Description: initialDesc,
		RecordedBy:  actor,
	}
	if err := tx.Create(&trackingLog).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat log tracking awal"})
		return
	}

	syncVehicleAvailability(tx, shipment.VehicleID)

	tx.Commit()

	// Reload complete shipment payload
	var created models.Shipment
	db.DB.Preload("Partner").Preload("Invoice").Preload("Vehicle").Preload("Items").Preload("Items.Product").Preload("TrackingLogs").First(&created, shipment.ID)
	c.JSON(http.StatusCreated, created)
}

func AddTrackingLog(c *gin.Context) {
	id := c.Param("id")
	var shipment models.Shipment
	if err := db.DB.First(&shipment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pengiriman tidak ditemukan"})
		return
	}

	var input AddTrackingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	nextStatus := strings.ToUpper(strings.TrimSpace(input.Status))
	if !canTransitionShipmentStatus(shipment.Status, nextStatus) {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Perubahan status dari %s ke %s tidak diizinkan", shipment.Status, nextStatus)})
		return
	}

	// Prevent bypassing return logging via plain tracking update
	if nextStatus == models.ShipmentStatusPartialReturn || nextStatus == models.ShipmentStatusReturned {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gunakan menu Barang Masuk Kembali (Retur) untuk mencatat pengembalian barang"})
		return
	}

	if nextStatus == models.ShipmentStatusCancelled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gunakan tombol Batalkan Pengiriman agar stok dikembalikan dengan benar"})
		return
	}

	tx := db.DB.Begin()
	now := time.Now()
	shipment.Status = nextStatus
	if nextStatus == models.ShipmentStatusInTransit && shipment.ShippedAt == nil {
		shipment.ShippedAt = &now
	}
	if nextStatus == models.ShipmentStatusDelivered && shipment.DeliveredAt == nil {
		shipment.DeliveredAt = &now
	}
	if v := strings.TrimSpace(input.CourierName); v != "" {
		shipment.CourierName = v
	}
	if v := strings.TrimSpace(input.DriverName); v != "" {
		shipment.DriverName = v
	}
	if v := strings.TrimSpace(input.VehicleNumber); v != "" {
		shipment.VehicleNumber = v
	}
	if v := strings.TrimSpace(input.TrackingCode); v != "" && v != shipment.TrackingCode {
		shipment.TrackingCode = v
	}
	if est := parseOptionalDate(input.EstimatedArrival); est != nil {
		shipment.EstimatedArrival = est
	}

	if err := tx.Save(&shipment).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui data pengiriman (cek keunikan kode tracking)"})
		return
	}

	desc := strings.TrimSpace(input.Description)
	if desc == "" {
		switch nextStatus {
		case models.ShipmentStatusInTransit:
			desc = fmt.Sprintf("Paket diserahkan ke kurir (%s) dan sedang dalam perjalanan.", shipment.CourierName)
		case models.ShipmentStatusDelivered:
			desc = fmt.Sprintf("Barang telah diterima oleh %s.", shipment.RecipientName)
		default:
			desc = "Pembaruan status pengiriman."
		}
	}

	logEntry := models.ShipmentTrackingLog{
		ShipmentID:    shipment.ID,
		Status:        nextStatus,
		Location:      strings.TrimSpace(input.Location),
		Description:   desc,
		ProofImageURL: strings.TrimSpace(input.ProofImageURL),
		RecordedBy:    currentUsername(c),
	}
	if err := tx.Create(&logEntry).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan log tracking"})
		return
	}

	syncVehicleAvailability(tx, shipment.VehicleID)

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{
		"message":  "Tracking pengiriman berhasil diperbarui",
		"shipment": shipment,
		"log":      logEntry,
	})
}

func UploadShipmentProof(c *gin.Context) {
	id := c.Param("id")
	var shipment models.Shipment
	if err := db.DB.First(&shipment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pengiriman tidak ditemukan"})
		return
	}

	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File bukti foto tidak ditemukan"})
		return
	}
	defer file.Close()

	const maxImageSize = 2 * 1024 * 1024
	if header.Size > maxImageSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ukuran foto melebihi 2MB"})
		return
	}

	data, err := io.ReadAll(io.LimitReader(file, maxImageSize+1))
	if err != nil || len(data) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal membaca file foto"})
		return
	}
	if len(data) > maxImageSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ukuran foto melebihi 2MB"})
		return
	}

	mimeType := http.DetectContentType(data)
	allowed := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
	}
	ext, ok := allowed[mimeType]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format file tidak didukung. Gunakan JPG, PNG, atau WebP"})
		return
	}

	shortUUID := uuid.New().String()[:8]
	filename := fmt.Sprintf("shp_%d_%s%s", shipment.ID, shortUUID, ext)

	imageURL, err := utils.UploadImage(c.Request.Context(), "shipments", filename, mimeType, data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengunggah foto bukti pengiriman"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"proof_image_url": imageURL,
		"message":         "Foto bukti pengiriman berhasil diunggah",
	})
}

func ReturnShipmentItems(c *gin.Context) {
	id := c.Param("id")
	var shipment models.Shipment
	if err := db.DB.Preload("Items").Preload("Items.Product").First(&shipment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pengiriman tidak ditemukan"})
		return
	}

	if shipment.Status == models.ShipmentStatusCancelled || shipment.Status == models.ShipmentStatusReturned {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pengiriman ini sudah selesai diretur penuh atau dibatalkan"})
		return
	}

	var input ReturnShipmentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	itemByID := make(map[uint]*models.ShipmentItem, len(shipment.Items))
	for i := range shipment.Items {
		itemByID[shipment.Items[i].ID] = &shipment.Items[i]
	}

	actor := currentUsername(c)
	tx := db.DB.Begin()

	var summaryParts []string
	for _, ret := range input.Items {
		sItem, ok := itemByID[ret.ShipmentItemID]
		if !ok {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Item pengiriman ID %d tidak ditemukan", ret.ShipmentItemID)})
			return
		}

		remaining := availableInShipment(*sItem)
		if ret.Quantity > remaining {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Jumlah kembali untuk '%s' (%d) melebihi sisa di armada (%d)", sItem.Product.Name, ret.Quantity, remaining)})
			return
		}

		condition := strings.ToUpper(strings.TrimSpace(ret.Condition))
		if condition == "" {
			condition = models.ReturnConditionGood
		}
		if condition != models.ReturnConditionGood && condition != models.ReturnConditionDamaged {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "Kondisi barang kembali harus GOOD atau DAMAGED"})
			return
		}

		restock := condition == models.ReturnConditionGood
		if ret.Restock != nil {
			restock = *ret.Restock
		}

		sItem.QuantityReturned += ret.Quantity
		if err := tx.Model(&models.ShipmentItem{}).Where("id = ?", sItem.ID).Update("quantity_returned", sItem.QuantityReturned).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui jumlah kembali item"})
			return
		}

		if restock {
			if err := tx.Model(&models.Product{}).Where("id = ?", sItem.ProductID).
				UpdateColumn("current_stock", gorm.Expr("current_stock + ?", ret.Quantity)).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengembalikan stok produk ke gudang"})
				return
			}

			reasonText := strings.TrimSpace(ret.Reason)
			if reasonText == "" {
				reasonText = "Barang kembali dari pengiriman"
			}
			invTx := models.InventoryTransaction{
				ProductID: sItem.ProductID,
				Type:      "SHIPMENT_RETURN",
				Quantity:  ret.Quantity,
				UnitPrice: sItem.Product.AverageHPP,
				Reference: fmt.Sprintf("%s — Masuk Kembali (%s)", shipment.ShipmentNumber, reasonText),
			}
			if err := tx.Create(&invTx).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat mutasi barang kembali di kartu stok"})
				return
			}
		}

		returnLog := models.ShipmentReturnLog{
			ShipmentID:     shipment.ID,
			ShipmentItemID: sItem.ID,
			ProductID:      sItem.ProductID,
			Quantity:       ret.Quantity,
			Condition:      condition,
			Restocked:      restock,
			Reason:         strings.TrimSpace(ret.Reason),
			RecordedBy:     actor,
		}
		if err := tx.Create(&returnLog).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan log barang masuk kembali"})
			return
		}

		condLabel := "Baik"
		if condition == models.ReturnConditionDamaged {
			condLabel = "Rusak"
		}
		summaryParts = append(summaryParts, fmt.Sprintf("%s x%d (%s)", sItem.Product.Name, ret.Quantity, condLabel))
	}

	newStatus := computeReturnStatus(shipment.Items)
	shipment.Status = newStatus
	if err := tx.Model(&models.Shipment{}).Where("id = ?", shipment.ID).Update("status", newStatus).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui status pengiriman"})
		return
	}

	location := strings.TrimSpace(input.Location)
	if location == "" {
		location = "Gudang Utama"
	}
	desc := fmt.Sprintf("Barang masuk kembali: %s.", strings.Join(summaryParts, ", "))
	if notes := strings.TrimSpace(input.Notes); notes != "" {
		desc = desc + " Catatan: " + notes
	}

	trackLog := models.ShipmentTrackingLog{
		ShipmentID:  shipment.ID,
		Status:      newStatus,
		Location:    location,
		Description: desc,
		RecordedBy:  actor,
	}
	if err := tx.Create(&trackLog).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat timeline retur pengiriman"})
		return
	}

	syncVehicleAvailability(tx, shipment.VehicleID)

	tx.Commit()

	var updated models.Shipment
	db.DB.
		Preload("Partner").
		Preload("Invoice").
		Preload("Items").
		Preload("Items.Product").
		Preload("TrackingLogs", func(d *gorm.DB) *gorm.DB { return d.Order("created_at desc") }).
		Preload("ReturnLogs", func(d *gorm.DB) *gorm.DB { return d.Order("created_at desc") }).
		Preload("ReturnLogs.Product").
		First(&updated, shipment.ID)

	c.JSON(http.StatusOK, gin.H{
		"message":  "Barang masuk kembali berhasil dicatat",
		"shipment": updated,
	})
}

func CancelShipment(c *gin.Context) {
	id := c.Param("id")
	var shipment models.Shipment
	if err := db.DB.Preload("Items").Preload("Items.Product").First(&shipment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pengiriman tidak ditemukan"})
		return
	}

	if shipment.Status != models.ShipmentStatusPreparing {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Hanya pengiriman berstatus PREPARING yang dapat dibatalkan. Untuk barang yang sudah dikirim, gunakan fitur Barang Masuk Kembali."})
		return
	}

	tx := db.DB.Begin()
	if shipment.DeductStock {
		for _, item := range shipment.Items {
			if err := tx.Model(&models.Product{}).Where("id = ?", item.ProductID).
				UpdateColumn("current_stock", gorm.Expr("current_stock + ?", item.QuantitySent)).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengembalikan stok saat pembatalan"})
				return
			}
			invTx := models.InventoryTransaction{
				ProductID: item.ProductID,
				Type:      "SHIPMENT_RETURN",
				Quantity:  item.QuantitySent,
				UnitPrice: item.Product.AverageHPP,
				Reference: fmt.Sprintf("%s — Pembatalan Pengiriman", shipment.ShipmentNumber),
			}
			if err := tx.Create(&invTx).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat jurnal pembatalan pengiriman"})
				return
			}
		}
	}

	if err := tx.Model(&models.Shipment{}).Where("id = ?", shipment.ID).Update("status", models.ShipmentStatusCancelled).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membatalkan pengiriman"})
		return
	}

	logEntry := models.ShipmentTrackingLog{
		ShipmentID:  shipment.ID,
		Status:      models.ShipmentStatusCancelled,
		Location:    "Gudang Utama",
		Description: "Pengiriman dibatalkan sebelum barang berangkat.",
		RecordedBy:  currentUsername(c),
	}
	if err := tx.Create(&logEntry).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat log pembatalan"})
		return
	}

	syncVehicleAvailability(tx, shipment.VehicleID)

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{"message": "Pengiriman berhasil dibatalkan"})
}

// GetPublicTracking serves non-sensitive tracking data without authentication using
// either tracking_code or shipment_number.
func GetPublicTracking(c *gin.Context) {
	code := strings.TrimSpace(c.Param("code"))
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nomor resi atau surat jalan wajib diisi"})
		return
	}

	var shipment models.Shipment
	err := db.DB.
		Preload("Items").
		Preload("Items.Product").
		Preload("TrackingLogs", func(d *gorm.DB) *gorm.DB {
			return d.Order("created_at desc")
		}).
		Where("UPPER(tracking_code) = UPPER(?) OR UPPER(shipment_number) = UPPER(?)", code, code).
		First(&shipment).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Nomor resi / surat jalan tidak ditemukan"})
		return
	}

	var company models.CompanyProfile
	db.DB.First(&company)

	publicItems := make([]gin.H, 0, len(shipment.Items))
	for _, it := range shipment.Items {
		publicItems = append(publicItems, gin.H{
			"product_name":      it.Product.Name,
			"sku":               it.Product.SKU,
			"quantity_sent":     it.QuantitySent,
			"quantity_returned": it.QuantityReturned,
		})
	}

	publicLogs := make([]gin.H, 0, len(shipment.TrackingLogs))
	for _, l := range shipment.TrackingLogs {
		publicLogs = append(publicLogs, gin.H{
			"status":          l.Status,
			"location":        l.Location,
			"description":     l.Description,
			"proof_image_url": l.ProofImageURL,
			"created_at":      l.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"company_name":        company.Name,
		"company_phone":       company.Phone,
		"shipment_number":     shipment.ShipmentNumber,
		"tracking_code":       shipment.TrackingCode,
		"status":              shipment.Status,
		"recipient_name":      shipment.RecipientName,
		"destination_address": shipment.DestinationAddress,
		"courier_name":        shipment.CourierName,
		"driver_name":         shipment.DriverName,
		"vehicle_number":      shipment.VehicleNumber,
		"shipped_at":          shipment.ShippedAt,
		"estimated_arrival":   shipment.EstimatedArrival,
		"delivered_at":        shipment.DeliveredAt,
		"created_at":          shipment.CreatedAt,
		"items":               publicItems,
		"tracking_logs":       publicLogs,
	})
}

// CreateInvoiceFromShipment creates a sales invoice from items carried in a standalone/canvas shipment
// without deducting warehouse stock again (since stock was already deducted on shipment departure).
func CreateInvoiceFromShipment(c *gin.Context) {
	id := c.Param("id")
	var shipment models.Shipment
	if err := db.DB.Preload("Items").Preload("Items.Product").First(&shipment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pengiriman tidak ditemukan"})
		return
	}

	if shipment.Status == models.ShipmentStatusCancelled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pengiriman yang sudah dibatalkan tidak dapat dibuatkan faktur"})
		return
	}
	if !shipment.DeductStock {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pengiriman ini sudah berasal dari faktur atau tidak memotong stok saat keluar"})
		return
	}

	var input CreateShipmentInvoiceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	invoiceStatus := strings.ToUpper(strings.TrimSpace(input.Status))
	if invoiceStatus == "" {
		invoiceStatus = "UNPAID"
	}
	if invoiceStatus != "UNPAID" && invoiceStatus != "PAID" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status faktur harus UNPAID atau PAID"})
		return
	}

	itemByID := make(map[uint]*models.ShipmentItem, len(shipment.Items))
	for i := range shipment.Items {
		itemByID[shipment.Items[i].ID] = &shipment.Items[i]
	}

	actor := currentUsername(c)
	tx := db.DB.Begin()

	partnerID := input.PartnerID
	if partnerID == 0 {
		var general models.Partner
		if err := tx.Where("type = ? AND name = ?", "client", "Pelanggan Umum").First(&general).Error; err != nil {
			general = models.Partner{Type: "client", Name: "Pelanggan Umum"}
			if err := tx.Create(&general).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyiapkan pelanggan umum"})
				return
			}
		}
		partnerID = general.ID
	}

	invoiceNumber := fmt.Sprintf("INV-%d", time.Now().Unix())
	isTaxable := false
	if input.IsTaxable != nil {
		isTaxable = *input.IsTaxable
	}

	shipmentIDCopy := shipment.ID
	invoice := models.Invoice{
		InvoiceNumber: invoiceNumber,
		PartnerID:     partnerID,
		ShipmentID:    &shipmentIDCopy,
		ShippingCost:  input.ShippingCost,
		Discount:      input.Discount,
		IsTaxable:     isTaxable,
		Status:        invoiceStatus,
	}

	if err := tx.Create(&invoice).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat faktur dari pengiriman"})
		return
	}

	var totalDPP float64
	var summaryParts []string
	for _, itemInput := range input.Items {
		sItem, ok := itemByID[itemInput.ShipmentItemID]
		if !ok {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Item pengiriman ID %d tidak ditemukan", itemInput.ShipmentItemID)})
			return
		}

		available := availableInShipment(*sItem)
		if itemInput.Quantity > available {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("Jumlah terjual untuk '%s' (%d) melebihi sisa di armada (%d)", sItem.Product.Name, itemInput.Quantity, available),
			})
			return
		}

		subtotal := float64(itemInput.Quantity) * itemInput.UnitPrice
		totalDPP += subtotal

		invoiceItem := models.InvoiceItem{
			InvoiceID: invoice.ID,
			ProductID: sItem.ProductID,
			Quantity:  itemInput.Quantity,
			UnitPrice: itemInput.UnitPrice,
			Subtotal:  subtotal,
			HPPAtSale: sItem.Product.AverageHPP,
		}
		if err := tx.Create(&invoiceItem).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan item faktur"})
			return
		}

		sItem.QuantityInvoiced += itemInput.Quantity
		if err := tx.Model(&models.ShipmentItem{}).Where("id = ?", sItem.ID).
			Update("quantity_invoiced", sItem.QuantityInvoiced).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui jumlah terjual pada pengiriman"})
			return
		}

		summaryParts = append(summaryParts, fmt.Sprintf("%s x%d", sItem.Product.Name, itemInput.Quantity))
	}

	ppnRate := 0.0
	if isTaxable {
		ppnRate = 11.0
		var profile models.CompanyProfile
		if err := tx.First(&profile).Error; err == nil && profile.PPNRate > 0 {
			ppnRate = profile.PPNRate
		}
	}

	totalPPN := totalDPP * (ppnRate / 100.0)
	invoice.TotalDPP = totalDPP
	invoice.TotalPPN = totalPPN
	invoice.GrandTotal = totalDPP + totalPPN + input.ShippingCost - input.Discount

	if err := tx.Save(&invoice).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyelesaikan total faktur"})
		return
	}

	desc := fmt.Sprintf("Faktur %s diterbitkan dari armada keliling: %s.", invoiceNumber, strings.Join(summaryParts, ", "))
	if strings.TrimSpace(input.Notes) != "" {
		desc += " Catatan: " + strings.TrimSpace(input.Notes)
	}
	logEntry := models.ShipmentTrackingLog{
		ShipmentID:  shipment.ID,
		Status:      shipment.Status,
		Location:    "Penjualan Lapangan",
		Description: desc,
		RecordedBy:  actor,
	}
	if err := tx.Create(&logEntry).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat log pembuatan faktur"})
		return
	}

	tx.Commit()
	db.DB.Preload("Partner").Preload("Items").Preload("Items.Product").First(&invoice, invoice.ID)
	c.JSON(http.StatusCreated, invoice)
}
