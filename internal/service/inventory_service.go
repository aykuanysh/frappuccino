package service

import (
	"errors"

	"git.platform.alem.school/amibragim/hot-coffee/internal/dal"
	"git.platform.alem.school/amibragim/hot-coffee/models"
)

type InventoryService struct {
	repo *dal.InventoryRepo
}

func NewInventoryService(dataDir string) *InventoryService {
	repo := dal.NewInventoryRepo(dataDir)
	return &InventoryService{repo: repo}
}

func (service *InventoryService) CreateInventoryItem(ingredientID, name string, quantity float64, unit string) (models.InventoryItem, error) {
	return models.InventoryItem{}, errors.New("not implemented")
}

func (service *InventoryService) GetAllInventoryItems() ([]models.InventoryItem, error) {
	return nil, errors.New("not implemented")
}

func (service *InventoryService) GetInventoryItem(itemID string) (models.InventoryItem, error) {
	return models.InventoryItem{}, errors.New("not implemented")
}

func (service *InventoryService) UpdateInventoryItem(itemID string, updatedItem models.InventoryItem) (models.InventoryItem, error) {
	return models.InventoryItem{}, errors.New("not implemented")
}

func (service *InventoryService) DeleteInventoryItem(itemID string) error {
	return errors.New("not implemented")
}
