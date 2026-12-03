package controllers

import (
	"testing"

	"trading-barang-vercel/backend/models"
)

func TestCanTransitionShipmentStatus(t *testing.T) {
	tests := []struct {
		current string
		next    string
		want    bool
	}{
		{models.ShipmentStatusPreparing, models.ShipmentStatusInTransit, true},
		{models.ShipmentStatusPreparing, models.ShipmentStatusDelivered, true},
		{models.ShipmentStatusPreparing, models.ShipmentStatusCancelled, true},
		{models.ShipmentStatusInTransit, models.ShipmentStatusInTransit, true},
		{models.ShipmentStatusInTransit, models.ShipmentStatusDelivered, true},
		{models.ShipmentStatusInTransit, models.ShipmentStatusCancelled, false},
		{models.ShipmentStatusDelivered, models.ShipmentStatusPartialReturn, true},
		{models.ShipmentStatusDelivered, models.ShipmentStatusReturned, true},
		{models.ShipmentStatusCancelled, models.ShipmentStatusInTransit, false},
		{models.ShipmentStatusPreparing, "UNKNOWN", false},
	}

	for _, tc := range tests {
		got := canTransitionShipmentStatus(tc.current, tc.next)
		if got != tc.want {
			t.Errorf("canTransitionShipmentStatus(%s -> %s) = %v, want %v", tc.current, tc.next, got, tc.want)
		}
	}
}

func TestComputeReturnStatus(t *testing.T) {
	partial := computeReturnStatus([]models.ShipmentItem{
		{QuantitySent: 10, QuantityReturned: 3},
		{QuantitySent: 5, QuantityReturned: 0},
	})
	if partial != models.ShipmentStatusPartialReturn {
		t.Fatalf("expected PARTIAL_RETURN, got %s", partial)
	}

	full := computeReturnStatus([]models.ShipmentItem{
		{QuantitySent: 10, QuantityReturned: 10},
		{QuantitySent: 5, QuantityReturned: 5},
	})
	if full != models.ShipmentStatusReturned {
		t.Fatalf("expected RETURNED, got %s", full)
	}

	none := computeReturnStatus([]models.ShipmentItem{
		{QuantitySent: 10, QuantityReturned: 0},
	})
	if none != models.ShipmentStatusDelivered {
		t.Fatalf("expected DELIVERED when no items returned, got %s", none)
	}
}

func TestDefaultDeductStock(t *testing.T) {
	invID := uint(12)
	trueVal := true
	falseVal := false

	if !defaultDeductStock(nil, nil) {
		t.Error("standalone shipment should deduct stock by default")
	}
	if defaultDeductStock(&invID, nil) {
		t.Error("invoice-linked shipment should NOT double-deduct stock by default")
	}
	if !defaultDeductStock(&invID, &trueVal) {
		t.Error("explicit true should override invoice default")
	}
	if defaultDeductStock(nil, &falseVal) {
		t.Error("explicit false should override standalone default")
	}
}

func TestAvailableInShipment(t *testing.T) {
	item := models.ShipmentItem{
		QuantitySent:     20,
		QuantityInvoiced: 12,
		QuantityReturned: 5,
	}
	if got := availableInShipment(item); got != 3 {
		t.Fatalf("expected 3 remaining in shipment, got %d", got)
	}

	exhausted := models.ShipmentItem{
		QuantitySent:     10,
		QuantityInvoiced: 6,
		QuantityReturned: 4,
	}
	if got := availableInShipment(exhausted); got != 0 {
		t.Fatalf("expected 0 remaining when invoiced+returned equals sent, got %d", got)
	}

	status := computeReturnStatus([]models.ShipmentItem{exhausted})
	if status != models.ShipmentStatusReturned {
		t.Fatalf("expected RETURNED when invoiced+returned covers sent, got %s", status)
	}
}
