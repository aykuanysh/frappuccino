package service

import (
	"fmt"
	"log/slog"

	"git.platform.alem.school/amibragim/hot-coffee/internal/dal"
	"git.platform.alem.school/amibragim/hot-coffee/models"
)

type InventoryService struct {
	repo dal.InventoryRepository
}

func NewInventoryService(dataDir string) *InventoryService {
	repo := dal.NewInventoryRepo(dataDir)
	return &InventoryService{repo: repo}
}

func (service *InventoryService) CreateInventoryItem(newItem models.InventoryItem) (models.InventoryItem, error) {
	if err := validateInventoryItemInput(newItem); err != nil {
		return models.InventoryItem{}, err
	}

	_, err := service.repo.GetInventoryItemByID(newItem.IngredientID)

	if err == nil {
		slog.Error("Attempted to create duplicate inventory item", "ingredient_id", newItem.IngredientID)
		return models.InventoryItem{}, fmt.Errorf("inventory item with ingredient ID %s already exists", newItem.IngredientID)
	}

	newItem, err = service.repo.CreateInventoryItem(newItem.IngredientID, newItem.Name, newItem.Quantity, newItem.Unit)
	if err != nil {
		slog.Error("Failed to create inventory item", "error", err)
		return models.InventoryItem{}, fmt.Errorf("failed to create inventory item: %w", err)
	}

	slog.Info("Inventory item created successfully", "ingredient_id", newItem.IngredientID)
	return newItem, nil
}

func (service *InventoryService) GetAllInventoryItems() ([]models.InventoryItem, error) {
	inventoryItems, err := service.repo.LoadInventory()
	if err != nil {
		slog.Error("Failed to load inventory", "error", err)
		return nil, fmt.Errorf("failed to load inventory: %w", err)
	}
	return inventoryItems, nil
}

func (service *InventoryService) GetInventoryItem(itemID string) (models.InventoryItem, error) {
	item, err := service.repo.GetInventoryItemByID(itemID)
	if err != nil {
		slog.Error("Failed to get inventory item", "ingredient_id", itemID, "error", err)
		return models.InventoryItem{}, fmt.Errorf("failed to get inventory item with ID %s: %w", itemID, err)
	}
	return item, nil
}

func (service *InventoryService) UpdateInventoryItem(itemID string, updatedItem models.InventoryItem) (models.InventoryItem, error) {
	if err := validateInventoryItemInput(updatedItem); err != nil {
		return models.InventoryItem{}, err
	}

	existingItem, err := service.repo.GetInventoryItemByID(itemID)
	if err != nil {
		slog.Error("Inventory item not found for update", "ingredient_id", itemID)
		return models.InventoryItem{}, fmt.Errorf("inventory item with ID %s not found", itemID)
	}

	updatedItem.IngredientID = existingItem.IngredientID
	updatedItem, err = service.repo.UpdateInventoryItem(itemID, updatedItem)
	if err != nil {
		slog.Error("Failed to update inventory item", "ingredient_id", itemID, "error", err)
		return models.InventoryItem{}, fmt.Errorf("failed to update inventory item: %w", err)
	}

	slog.Info("Inventory item updated successfully", "ingredient_id", itemID)
	return updatedItem, nil
}

func (service *InventoryService) DeleteInventoryItem(itemID string) error {
	_, err := service.repo.GetInventoryItemByID(itemID)
	if err != nil {
		slog.Error("Inventory item not found for deletion", "ingredient_id", itemID, "error", err)
		return fmt.Errorf("inventory item with ID %s not found", itemID)
	}

	err = service.repo.DeleteInventoryItem(itemID)
	if err != nil {
		slog.Error("Failed to delete inventory item", "ingredient_id", itemID, "error", err)
		return fmt.Errorf("failed to delete inventory item: %w", err)
	}

	slog.Info("Inventory item deleted successfully", "ingredient_id", itemID)
	return nil
}

func validateInventoryItemInput(item models.InventoryItem) error {
	if item.IngredientID == "" || item.Name == "" || item.Unit == "" {
		return fmt.Errorf("ingredient ID, name, and unit must not be empty")
	}
	if item.Quantity <= 0 {
		return fmt.Errorf("quantity must be greater than zero")
	}
	return nil
}
