package service

import (
	"errors"

	"git.platform.alem.school/amibragim/hot-coffee/internal/dal"
	"git.platform.alem.school/amibragim/hot-coffee/models"
)

type MenuService struct {
	menuRepo      *dal.MenuRepo
	inventoryRepo *dal.InventoryRepo
}

func NewMenuService(menuRepo *dal.MenuRepo, inventoryRepo *dal.InventoryRepo) *MenuService {
	return &MenuService{
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (service MenuService) CreateMenuItem(itemID, name, description string, price float64, ingredients []models.MenuItemIngredient) (models.MenuItem, error) {
	return models.MenuItem{}, errors.New("not implemented")
}

func (service MenuService) GetAllMenuItems() ([]models.MenuItem, error) {
	return []models.MenuItem{}, errors.New("not implemented")
}

func (service MenuService) GetMenuItem(itemID string) (models.MenuItem, error) {
	return models.MenuItem{}, errors.New("not implemented")
}

func (service MenuService) UpdateMenuItem(itemID string, updatedMenuItem models.MenuItem) (models.MenuItem, error) {
	return models.MenuItem{}, errors.New("not implemented")
}

func (service MenuService) DeleteMenuItem(itemID string) error {
	return errors.New("not implemented")
}
