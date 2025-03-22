package dal

import (
	"errors"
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
	return models.InventoryItem{}, errors.New("not implemented")
}

func (repo *InventoryRepo) LoadInventory() ([]models.InventoryItem, error) {
	return nil, errors.New("not implemented")
}

func (repo *InventoryRepo) GetInventoryItemByID(itemID string) (models.InventoryItem, error) {
	return models.InventoryItem{}, errors.New("not implemented")
}

func (repo *InventoryRepo) UpdateInventoryItem(itemID string, updatedInventoryItem models.InventoryItem) (models.InventoryItem, error) {
	return models.InventoryItem{}, errors.New("not implemented")
}

func (repo *InventoryRepo) DeleteInventoryItem(itemID string) error {
	return errors.New("not implemented")
}

func (repo *InventoryRepo) SaveInventory(inventoryItems []models.InventoryItem) error {
	return errors.New("not implemented")
}
