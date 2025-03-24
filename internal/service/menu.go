package service

import "git.platform.alem.school/amibragim/hot-coffee/models"

type MenuServiceInterface interface {
	CreateMenuItem(newItem models.MenuItem) (models.MenuItem, error)
	GetAllMenuItems() ([]models.MenuItem, error)
	GetMenuItem(itemID string) (models.MenuItem, error)
	UpdateMenuItem(itemID string, updatedMenuItem models.MenuItem) (models.MenuItem, error)
	DeleteMenuItem(itemID string) error
}
