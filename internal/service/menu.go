package service

import "git.platform.alem.school/amibragim/hot-coffee/models"

type MenuServiceInterface interface {
	CreateMenuItem(itemID, name, description string, price float64, ingredients []models.MenuItemIngredient) (*models.MenuItem, error)
	GetAllMenuItems() ([]*models.MenuItem, error)
	GetMenuItem(itemID string) (*models.MenuItem, error)
	UpdateMenuItem(itemID string, updatedMenuItem *models.MenuItem) (*models.MenuItem, error)
	DeleteMenuItem(itemID string) error
}
