package service

import (
	"database/sql"
	"fmt"
	"frappuccino/internal/dal"
	"frappuccino/models"
	"log/slog"
)

type InventoryService struct {
	repo dal.InventoryRepository
}

func NewInventoryService(db *sql.DB) *InventoryService {
	repo := dal.NewInventoryRepo(db)
	return &InventoryService{repo: repo}
}

func (service *InventoryService) CreateInventoryItem(newItem models.InventoryItem) (models.InventoryItem, error) {
	if err := validateInventoryItemInput(newItem); err != nil {
		return models.InventoryItem{}, err
	}

	createdItem, err := service.repo.CreateInventoryItem(newItem.Name, newItem.Quantity, newItem.Unit)
	if err != nil {
		slog.Error("Failed to create inventory item", "error", err)
		return models.InventoryItem{}, fmt.Errorf("failed to create inventory item: %w", err)
	}

	slog.Info("Inventory item created successfully", "name", newItem.Name)
	return createdItem, nil
}

func (service *InventoryService) GetAllInventoryItems() ([]models.InventoryItem, error) {
	inventoryItems, err := service.repo.LoadInventory()
	if err != nil {
		slog.Error("Failed to load inventory", "error", err)
		return nil, fmt.Errorf("failed to load inventory: %w", err)
	}
	return inventoryItems, nil
}

func (service *InventoryService) GetInventoryItem(itemID int) (models.InventoryItem, error) {
	item, err := service.repo.GetInventoryItemByID(itemID)
	if err != nil {
		slog.Error("Failed to get inventory item", "inventory_id", itemID, "error", err)
		return models.InventoryItem{}, fmt.Errorf("failed to get inventory item with ID %d: %w", itemID, err)
	}
	return item, nil
}

func (service *InventoryService) UpdateInventoryItem(itemID int, updatedItem models.InventoryItem) (models.InventoryItem, error) {
	if err := validateInventoryItemInput(updatedItem); err != nil {
		return models.InventoryItem{}, err
	}

	_, err := service.repo.GetInventoryItemByID(itemID)
	if err != nil {
		slog.Error("Inventory item not found for update", "inventory_id", itemID)
		return models.InventoryItem{}, fmt.Errorf("inventory item with ID %d not found", itemID)
	}

	updatedItem.InventoryID = itemID
	updatedItem, err = service.repo.UpdateInventoryItem(itemID, updatedItem)
	if err != nil {
		slog.Error("Failed to update inventory item", "inventory_id", itemID, "error", err)
		return models.InventoryItem{}, fmt.Errorf("failed to update inventory item: %w", err)
	}

	slog.Info("Inventory item updated successfully", "inventory_id", itemID)
	return updatedItem, nil
}

func (service *InventoryService) DeleteInventoryItem(itemID int) error {
	_, err := service.repo.GetInventoryItemByID(itemID)
	if err != nil {
		slog.Error("Inventory item not found for deletion", "inventory_id", itemID, "error", err)
		return fmt.Errorf("inventory item with ID %d not found", itemID)
	}

	err = service.repo.DeleteInventoryItem(itemID)
	if err != nil {
		slog.Error("Failed to delete inventory item", "inventory_id", itemID, "error", err)
		return fmt.Errorf("failed to delete inventory item: %w", err)
	}

	slog.Info("Inventory item deleted successfully", "inventory_id", itemID)
	return nil
}

func validateInventoryItemInput(item models.InventoryItem) error {
	if item.Name == "" || item.Unit == "" {
		return fmt.Errorf("name and unit must not be empty")
	}
	if item.Quantity <= 0 {
		return fmt.Errorf("quantity must be greater than zero")
	}
	return nil
}
