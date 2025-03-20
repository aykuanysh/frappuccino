package service

import "git.platform.alem.school/amibragim/hot-coffee/models"

type InventoryServiceInterface interface {
	CreateInventoryItem(ingredientID, name string, quantity float64, unit string) (*models.InventoryItem, error)
	GetAllInventoryItems() ([]*models.InventoryItem, error)
	GetInventoryItem(itemID string) (*models.InventoryItem, error)
	UpdateInventoryItem(itemID string, updatedItem *models.InventoryItem) (*models.InventoryItem, error)
	DeleteInventoryItem(itemID string) error
}
