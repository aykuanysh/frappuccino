package dal

import "git.platform.alem.school/amibragim/hot-coffee/models"

type MenuRepository interface {
	CreateMenuItem(itemID, name, description string, price float64, ingredients []models.MenuItemIngredient) (models.MenuItem, error)
	LoadMenuItems() ([]models.MenuItem, error)
	GetMenuItemByID(menuItemID string) (models.MenuItem, error)
	UpdateMenuItem(itemID string, updatedMenuItem models.MenuItem) (models.MenuItem, error)
	DeleteMenuItem(itemID string) error
	SaveMenuItems([]models.MenuItem) error
}
