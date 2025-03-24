package dal

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"git.platform.alem.school/amibragim/hot-coffee/models"
)

type InventoryRepo struct {
	jsonPath string
}

func NewInventoryRepo(dataDir string) *InventoryRepo {
	return &InventoryRepo{jsonPath: filepath.Join(dataDir, "inventory.json")}
}

func (repo *InventoryRepo) CreateInventoryItem(ingredientID, name string, quantity float64, unit string) (models.InventoryItem, error) {
	inventoryItems, err := repo.LoadInventory()
	if err != nil {
		slog.Error("Failed to load inventory items", "error", err)
		return models.InventoryItem{}, fmt.Errorf("failed to load inventory items: %v", err)
	}

	for _, inventoryItem := range inventoryItems {
		if inventoryItem.IngredientID == ingredientID {
			slog.Error("Inventory item already exists", "ingredient_id", ingredientID)
			return models.InventoryItem{}, fmt.Errorf("inventory item with ID %s already exists", ingredientID)
		}
	}

	newInventoryItem := models.InventoryItem{
		IngredientID: ingredientID,
		Name:         name,
		Quantity:     quantity,
		Unit:         unit,
	}

	inventoryItems = append(inventoryItems, newInventoryItem)

	err = repo.SaveInventory(inventoryItems)
	if err != nil {
		slog.Error("Failed to save new inventory item", "error", err)
		return models.InventoryItem{}, fmt.Errorf("failed to save new inventory item: %v", err)
	}

	slog.Info("Inventory item created successfully", "ingredient_id", newInventoryItem.IngredientID, "name", newInventoryItem.Name)
	return newInventoryItem, nil
}

func (repo *InventoryRepo) LoadInventory() ([]models.InventoryItem, error) {
	file, err := os.Open(repo.jsonPath)
	if err != nil {
		slog.Error("Failed to open the `inventory.json` file")
		return nil, fmt.Errorf("failed to open the `inventory.json` file: %v", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			slog.Error("Failed to close `inventory.json` file", "error", err)
		}
	}()

	var inventoryItems []models.InventoryItem
	err = json.NewDecoder(file).Decode(&inventoryItems)
	if err != nil && err != io.EOF {
		slog.Error("Failed to decode the `inventory.json`", "error", err)
		return nil, fmt.Errorf("failed to decode `inventory.json`: %v", err)
	}

	return inventoryItems, nil
}

func (repo *InventoryRepo) GetInventoryItemByID(itemID string) (models.InventoryItem, error) {
	inventoryItems, err := repo.LoadInventory()
	if err != nil {
		slog.Error("Failed to load inventory items", "error", err)
		return models.InventoryItem{}, fmt.Errorf("failed to load inventory items: %v", err)
	}

	for _, inventoryItem := range inventoryItems {
		if inventoryItem.IngredientID == itemID {
			return inventoryItem, nil
		}
	}

	slog.Error("Inventory item not found", "ingredient_id", itemID)
	return models.InventoryItem{}, fmt.Errorf("inventory item with ID %s not found", itemID)
}

func (repo *InventoryRepo) UpdateInventoryItem(itemID string, updatedInventoryItem models.InventoryItem) (models.InventoryItem, error) {
	inventoryItems, err := repo.LoadInventory()
	if err != nil {
		slog.Error("Failed to load inventory items", "error", err)
		return models.InventoryItem{}, fmt.Errorf("failed to load inventory items: %v", err)
	}

	var itemFound bool
	for i, inventoryItem := range inventoryItems {
		if inventoryItem.IngredientID == itemID {
			inventoryItems[i] = updatedInventoryItem
			itemFound = true
			break
		}
	}

	if !itemFound {
		slog.Error("Inventory item not found", "ingredient_id", itemID)
		return models.InventoryItem{}, fmt.Errorf("inventory item with ID %s not found", itemID)
	}

	err = repo.SaveInventory(inventoryItems)
	if err != nil {
		slog.Error("Failed to save updated inventory item", "error", err)
		return models.InventoryItem{}, fmt.Errorf("failed to save updated inventory item: %v", err)
	}

	slog.Info("Inventory item updated successfully", "inventory_item_id", itemID)
	return updatedInventoryItem, nil
}

func (repo *InventoryRepo) DeleteInventoryItem(itemID string) error {
	inventoryItems, err := repo.LoadInventory()
	if err != nil {
		slog.Error("Failed to load inventory items", "error", err)
		return fmt.Errorf("failed to load inventory items: %v", err)
	}

	var itemFound bool
	var updatedInventoryItems []models.InventoryItem
	for _, inventoryItem := range inventoryItems {
		if inventoryItem.IngredientID == itemID {
			itemFound = true
			continue
		}
		updatedInventoryItems = append(updatedInventoryItems, inventoryItem)
	}

	if !itemFound {
		slog.Error("Inventory item not found", "ingredient_id", itemID)
		return fmt.Errorf("inventory item with ID %s not found", itemID)
	}

	err = repo.SaveInventory(updatedInventoryItems)
	if err != nil {
		slog.Error("Failed to save the updated inventory items after deletion", "error", err)
		return fmt.Errorf("failed to save the updated inventory items after deletion: %v", err)
	}

	slog.Info("Inventory item deleted successfully", "ingredient_id", itemID)
	return nil
}

func (repo *InventoryRepo) SaveInventory(inventoryItems []models.InventoryItem) error {
	file, err := os.Create(repo.jsonPath)
	if err != nil {
		slog.Error("Failed to create a new `inventory.json` file", "error", err)
		return fmt.Errorf("failed to create a new `inventory.json` file: %v", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			slog.Error("Failed to close `inventory.json` file", "error", err)
		}
	}()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(inventoryItems)
	if err != nil {
		slog.Error("Failed to encode the data to `inventory.json`", "error", err)
		return fmt.Errorf("failed to encode the data to `inventory.json`: %v", err)
	}

	return nil
}
