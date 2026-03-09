package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"trackdonation-service/internal/models"

	"github.com/google/uuid"
)

type RecordDonationRequest struct {
	IncidentID      string                `json:"incidentId"`
	DonorName       string                `json:"donorName"`
	StorageLocation string                `json:"storageLocation"`
	Items           []DonationItemInput   `json:"items"`
	IdempotencyKey  string                `json:"idempotencyKey"`
	Status          models.DonationStatus `json:"status"`
}

type DonationItemInput struct {
	Category models.ItemCategory `json:"category"`
	ItemName string              `json:"itemName"`
	Quantity int                 `json:"quantity"`
}

type DonationReceiptInfo struct {
	DonationID string    `json:"donationId"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
}

type DonationRepository interface {
	SaveReceipt(ctx context.Context, receipt models.DonationReceipt) error
	AddInventory(ctx context.Context, incidentId string, item DonationItemInput) error
	GetInventoryByIncident(ctx context.Context, incidentId string) ([]models.InventoryState, error)
	GetSpecificInventory(ctx context.Context, incidentId string, category models.ItemCategory, itemName string) (*models.InventoryState, error)
	UpdateInventory(ctx context.Context, inv *models.InventoryState) error
	SaveAllocationRecord(ctx context.Context, record models.AllocationRecord) error
}

type DonationService struct {
	repo DonationRepository
}

func NewDonationService(repo DonationRepository) *DonationService {
	return &DonationService{repo: repo}
}

func (s *DonationService) RecordDonation(ctx context.Context, req RecordDonationRequest) (*DonationReceiptInfo, error) {
	fullUUID := uuid.New().String()
	shortUUID := strings.ToUpper(strings.ReplaceAll(fullUUID, "-", "")[:8])
	generatedDonationID := "DON-" + shortUUID

	itemsJsonBytes, err := json.Marshal(req.Items)
	if err != nil {
		return nil, fmt.Errorf("failed to process items: %w", err)
	}

	receipt := models.DonationReceipt{
		DonationID:      generatedDonationID,
		IncidentID:      req.IncidentID,
		DonorName:       req.DonorName,
		StorageLocation: req.StorageLocation,
		Items:           string(itemsJsonBytes),
		Status:          req.Status,
		CreatedAt:       time.Now(),
		IdempotencyKey:  req.IdempotencyKey,
	}

	err = s.repo.SaveReceipt(ctx, receipt)
	if err != nil {
		return nil, fmt.Errorf("failed to save donation receipt: %w", err)
	}

	if req.Status == models.DonationStatusReceived {
		for _, item := range req.Items {
			err = s.repo.AddInventory(ctx, req.IncidentID, item)
			if err != nil {
				fmt.Printf(" Warning: Failed to update inventory for item %s\n", item.ItemName)
			}
		}
	} else {
		fmt.Printf("Donation %s is %s, skipped inventory update.\n", generatedDonationID, req.Status)
	}

	return &DonationReceiptInfo{
		DonationID: generatedDonationID,
		Status:     string(receipt.Status),
		CreatedAt:  receipt.CreatedAt,
	}, nil
}

// ==========================================
type InventoryInfo struct {
	IncidentID   string              `json:"incidentId"`
	Category     models.ItemCategory `json:"category"`
	ItemName     string              `json:"itemName"`
	AvailableQty int                 `json:"availableQty"`
	UpdatedAt    time.Time           `json:"updatedAt"`
}

type AllocationRequestMessage struct {
	IncidentID     string              `json:"incidentId"`
	ReferenceReqID string              `json:"referenceReqId"`
	ItemCategory   models.ItemCategory `json:"itemCategory"`
	ItemName       string              `json:"itemName"`
	AmountNeeded   int                 `json:"amountNeeded"`
	RequestingUnit string              `json:"requestingUnit"`
}

func (s *DonationService) GetInventoryByIncident(ctx context.Context, incidentId string) ([]InventoryInfo, error) {
	states, err := s.repo.GetInventoryByIncident(ctx, incidentId)
	if err != nil {
		return nil, fmt.Errorf("failed to get inventory: %w", err)
	}

	var results []InventoryInfo
	for _, state := range states {
		results = append(results, InventoryInfo{
			IncidentID:   state.IncidentID,
			Category:     state.Category,
			ItemName:     state.ItemName,
			AvailableQty: state.AvailableQty,
			UpdatedAt:    state.UpdatedAt,
		})
	}
	return results, nil
}

func (s *DonationService) AllocateItem(ctx context.Context, req AllocationRequestMessage) (*models.AllocationRecord, error) {
	fullUUID := uuid.New().String()
	shortUUID := strings.ToUpper(strings.ReplaceAll(fullUUID, "-", "")[:8])
	txnID := "TXN-" + shortUUID

	record := models.AllocationRecord{
		TransactionID:  txnID,
		ReferenceReqID: req.ReferenceReqID,
		IncidentID:     req.IncidentID,
		ItemCategory:   req.ItemCategory,
		ItemName:       req.ItemName,
		RequestingUnit: req.RequestingUnit,
		ContactEmail:   "contact@rescue.com",
		CreatedAt:      time.Now(),
	}

	inv, err := s.repo.GetSpecificInventory(ctx, req.IncidentID, req.ItemCategory, req.ItemName)
	if err != nil {
		return nil, fmt.Errorf("error fetching inventory: %w", err)
	}

	if inv == nil {
		record.Status = models.AllocStatusFailed
		record.AllocatedAmount = 0
	} else {
		if inv.AvailableQty >= req.AmountNeeded {

			inv.AvailableQty -= req.AmountNeeded
			inv.UpdatedAt = time.Now()

			if inv.AvailableQty == 0 {
				inv.Status = models.InvStatusOutOfStock
			}

			err = s.repo.UpdateInventory(ctx, inv)
			if err != nil {
				return nil, fmt.Errorf("failed to update inventory: %w", err)
			}

			record.Status = models.AllocStatusSuccess
			record.AllocatedAmount = req.AmountNeeded

		} else {
			record.Status = models.AllocStatusFailed
			record.AllocatedAmount = 0
		}
	}

	err = s.repo.SaveAllocationRecord(ctx, record)
	if err != nil {
		return nil, fmt.Errorf("failed to save allocation record: %w", err)
	}

	return &record, nil
}
