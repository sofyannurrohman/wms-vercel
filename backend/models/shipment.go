package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	ShipmentStatusPreparing     = "PREPARING"
	ShipmentStatusInTransit     = "IN_TRANSIT"
	ShipmentStatusDelivered     = "DELIVERED"
	ShipmentStatusPartialReturn = "PARTIAL_RETURN"
	ShipmentStatusReturned      = "RETURNED"
	ShipmentStatusCancelled     = "CANCELLED"

	ReturnConditionGood    = "GOOD"
	ReturnConditionDamaged = "DAMAGED"
)

type Shipment struct {
	gorm.Model
	ShipmentNumber     string                `gorm:"uniqueIndex;not null" json:"shipment_number"`
	TrackingCode       string                `gorm:"uniqueIndex;not null" json:"tracking_code"`
	InvoiceID          *uint                 `json:"invoice_id"`
	Invoice            *Invoice              `gorm:"foreignKey:InvoiceID" json:"invoice,omitempty"`
	PartnerID          *uint                 `json:"partner_id"`
	Partner            *Partner              `gorm:"foreignKey:PartnerID" json:"partner,omitempty"`
	VehicleID          *uint                 `json:"vehicle_id"`
	Vehicle            *Vehicle              `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	RecipientName      string                `gorm:"not null" json:"recipient_name"`
	RecipientPhone     string                `json:"recipient_phone"`
	DestinationAddress string                `json:"destination_address"`
	CourierName        string                `json:"courier_name"`
	DriverName         string                `json:"driver_name"`
	VehicleNumber      string                `json:"vehicle_number"`
	Status             string                `gorm:"default:'PREPARING';not null" json:"status"`
	DeductStock        bool                  `gorm:"default:true" json:"deduct_stock"`
	ShippedAt          *time.Time            `json:"shipped_at"`
	EstimatedArrival   *time.Time            `json:"estimated_arrival"`
	DeliveredAt        *time.Time            `json:"delivered_at"`
	Notes              string                `json:"notes"`
	CreatedBy          string                `json:"created_by"`
	Items              []ShipmentItem        `gorm:"foreignKey:ShipmentID" json:"items"`
	TrackingLogs       []ShipmentTrackingLog `gorm:"foreignKey:ShipmentID" json:"tracking_logs"`
	ReturnLogs         []ShipmentReturnLog   `gorm:"foreignKey:ShipmentID" json:"return_logs"`
}

type ShipmentItem struct {
	gorm.Model
	ShipmentID       uint    `gorm:"not null;index" json:"shipment_id"`
	ProductID        uint    `gorm:"not null" json:"product_id"`
	QuantitySent     int     `gorm:"not null" json:"quantity_sent"`
	QuantityInvoiced int     `gorm:"default:0" json:"quantity_invoiced"`
	QuantityReturned int     `gorm:"default:0" json:"quantity_returned"`
	Notes            string  `json:"notes"`
	Product          Product `gorm:"foreignKey:ProductID" json:"product"`
}

type ShipmentTrackingLog struct {
	gorm.Model
	ShipmentID    uint   `gorm:"not null;index" json:"shipment_id"`
	Status        string `gorm:"not null" json:"status"`
	Location      string `json:"location"`
	Description   string `json:"description"`
	ProofImageURL string `json:"proof_image_url"`
	RecordedBy    string `json:"recorded_by"`
}

type ShipmentReturnLog struct {
	gorm.Model
	ShipmentID     uint    `gorm:"not null;index" json:"shipment_id"`
	ShipmentItemID uint    `gorm:"not null" json:"shipment_item_id"`
	ProductID      uint    `gorm:"not null" json:"product_id"`
	Quantity       int     `gorm:"not null" json:"quantity"`
	Condition      string  `gorm:"not null;default:'GOOD'" json:"condition"` // GOOD or DAMAGED
	Restocked      bool    `gorm:"default:true" json:"restocked"`
	Reason         string  `json:"reason"`
	RecordedBy     string  `json:"recorded_by"`
	Product        Product `gorm:"foreignKey:ProductID" json:"product"`
}
