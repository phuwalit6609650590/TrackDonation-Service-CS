package models

import "time"

type ItemCategory string

const (
	CategoryWater    ItemCategory = "WATER"
	CategoryFood     ItemCategory = "FOOD"
	CategoryMedicine ItemCategory = "MEDICINE"
	CategoryUtility  ItemCategory = "UTILITY"
	CategoryOther    ItemCategory = "OTHER"
)

type AllocationStatus string

const (
	AllocStatusSuccess   AllocationStatus = "SUCCESS"
	AllocStatusFailed    AllocationStatus = "FAILED"
	AllocStatusConfirmed AllocationStatus = "CONFIRMED"
)

type DonationStatus string

const (
	DonationStatusPending   DonationStatus = "PENDING"
	DonationStatusReceived  DonationStatus = "RECEIVED"
	DonationStatusCancelled DonationStatus = "CANCELLED"
)

type InventoryStatus string

const (
	InvStatusInStock    InventoryStatus = "IN_STOCK"
	InvStatusOutOfStock InventoryStatus = "OUT_OF_STOCK"
)

type DonationReceipt struct {
	DonationID      string         `dynamodbav:"donation_id"`
	IncidentID      string         `dynamodbav:"incident_id"`
	DonorName       string         `dynamodbav:"donor_name"`
	StorageLocation string         `dynamodbav:"storage_location"`
	Items           string         `dynamodbav:"items"`
	Status          DonationStatus `dynamodbav:"status"`
	CreatedAt       time.Time      `dynamodbav:"created_at"`
	IdempotencyKey  string         `dynamodbav:"idempotency_key"`
}

type InventoryState struct {
	InventoryID  string          `dynamodbav:"inventory_id"`
	IncidentID   string          `dynamodbav:"incident_id"`
	Category     ItemCategory    `dynamodbav:"category"`
	ItemName     string          `dynamodbav:"item_name"`
	AvailableQty int             `dynamodbav:"available_qty"`
	Status       InventoryStatus `dynamodbav:"status"`
	UpdatedAt    time.Time       `dynamodbav:"updated_at"`
	Version      int64           `dynamodbav:"version"`
}

type AllocationRecord struct {
	TransactionID   string           `dynamodbav:"transaction_id"`
	ReferenceReqID  string           `dynamodbav:"reference_req_id"`
	IncidentID      string           `dynamodbav:"incident_id"`
	ItemCategory    ItemCategory     `dynamodbav:"item_category"`
	ItemName        string           `dynamodbav:"item_name"`
	AllocatedAmount int              `dynamodbav:"allocated_amount"`
	RequestingUnit  string           `dynamodbav:"requesting_unit"`
	ContactEmail    string           `dynamodbav:"contact_email"`
	Status          AllocationStatus `dynamodbav:"status"`
	CreatedAt       time.Time        `dynamodbav:"created_at"`
}
