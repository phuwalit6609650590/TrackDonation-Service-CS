package repository

import (
	"context"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"

	"trackdonation-service/internal/models"
	"trackdonation-service/internal/service"
)

type DynamoDBRepository struct {
	client          *dynamodb.Client
	receiptTable    string
	inventoryTable  string
	allocationTable string
}

func NewDynamoDBRepository(client *dynamodb.Client) *DynamoDBRepository {
	return &DynamoDBRepository{
		client:          client,
		receiptTable:    "donation_receipts",
		inventoryTable:  "inventory_states",
		allocationTable: "allocation_records",
	}
}

func (r *DynamoDBRepository) SaveReceipt(ctx context.Context, receipt models.DonationReceipt) error {
	item, err := attributevalue.MarshalMap(receipt)
	if err != nil {
		return err
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.receiptTable),
		Item:      item,
	})
	return err
}

func (r *DynamoDBRepository) GetSpecificInventory(ctx context.Context, incidentId string, category models.ItemCategory, itemName string) (*models.InventoryState, error) {

	out, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.inventoryTable),
		FilterExpression: aws.String("incident_id = :inc AND category = :cat AND item_name = :item"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":inc":  &types.AttributeValueMemberS{Value: incidentId},
			":cat":  &types.AttributeValueMemberS{Value: string(category)},
			":item": &types.AttributeValueMemberS{Value: itemName},
		},
	})
	if err != nil {
		return nil, err
	}
	if len(out.Items) == 0 {
		return nil, nil
	}

	var inv models.InventoryState
	err = attributevalue.UnmarshalMap(out.Items[0], &inv)
	return &inv, err
}

func (r *DynamoDBRepository) AddInventory(ctx context.Context, incidentId string, item service.DonationItemInput) error {
	existingInv, err := r.GetSpecificInventory(ctx, incidentId, item.Category, item.ItemName)
	if err != nil {
		return err
	}

	if existingInv != nil {
		existingInv.AvailableQty += item.Quantity
		existingInv.UpdatedAt = time.Now()
		existingInv.Status = models.InvStatusInStock
		return r.UpdateInventory(ctx, existingInv)
	}

	fullUUID := uuid.New().String()
	newInvID := "INV-" + strings.ToUpper(strings.ReplaceAll(fullUUID, "-", "")[:8])
	newInv := models.InventoryState{
		InventoryID:  newInvID,
		IncidentID:   incidentId,
		Category:     item.Category,
		ItemName:     item.ItemName,
		AvailableQty: item.Quantity,
		Status:       models.InvStatusInStock,
		UpdatedAt:    time.Now(),
	}

	return r.UpdateInventory(ctx, &newInv)
}

func (r *DynamoDBRepository) UpdateInventory(ctx context.Context, inv *models.InventoryState) error {
	itemMap, err := attributevalue.MarshalMap(inv)
	if err != nil {
		return err
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.inventoryTable),
		Item:      itemMap,
	})
	return err
}

func (r *DynamoDBRepository) GetInventoryByIncident(ctx context.Context, incidentId string) ([]models.InventoryState, error) {
	out, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.inventoryTable),
		FilterExpression: aws.String("incident_id = :inc"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":inc": &types.AttributeValueMemberS{Value: incidentId},
		},
	})
	if err != nil {
		return nil, err
	}

	var states []models.InventoryState
	err = attributevalue.UnmarshalListOfMaps(out.Items, &states)
	return states, err
}

func (r *DynamoDBRepository) SaveAllocationRecord(ctx context.Context, record models.AllocationRecord) error {
	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return err
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.allocationTable),
		Item:      item,
	})
	return err
}
