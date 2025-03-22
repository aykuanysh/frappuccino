package dal

import "git.platform.alem.school/amibragim/hot-coffee/models"

type InventoryRepository interface {
	CreateInventoryItem(ingredientID, name string, quantity float64, unit string) (models.InventoryItem, error)
	LoadInventory() ([]models.InventoryItem, error)
	GetInventoryItemByID(itemID string) (models.InventoryItem, error)
	UpdateInventoryItem(itemID string, updatedInventoryItem models.InventoryItem) (models.InventoryItem, error)
	DeleteInventoryItem(itemID string) error
	SaveInventory(inventoryItems []models.InventoryItem) error
}
