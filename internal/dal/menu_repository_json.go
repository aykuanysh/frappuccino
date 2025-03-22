package dal

import (
	"errors"
	"path/filepath"

	"git.platform.alem.school/amibragim/hot-coffee/models"
)

type MenuRepo struct {
	jsonPath string
}

func NewMenuRepo(dataDir string) *MenuRepo {
	return &MenuRepo{jsonPath: filepath.Join(dataDir, "menu_items.json")}
}

func (repo *MenuRepo) CreateMenuItem(itemID, name, description string, price float64, ingredients []models.MenuItemIngredient) (models.MenuItem, error) {
	return models.MenuItem{}, errors.New("not implemented")
}

func (repo *MenuRepo) LoadMenuItems() ([]models.MenuItem, error) {
	return nil, errors.New("not implemented")
}

func (repo *MenuRepo) GetMenuItemByID(menuItemID string) (models.MenuItem, error) {
	return models.MenuItem{}, errors.New("not implemented")
}

func (repo *MenuRepo) UpdateMenuItem(itemID string, updatedMenuItem models.MenuItem) (models.MenuItem, error) {
	return models.MenuItem{}, errors.New("not implemented")
}

func (repo *MenuRepo) DeleteMenuItem(itemID string) error {
	return errors.New("not implemented")
}

func (repo *MenuRepo) SaveMenuItems([]models.MenuItem) error {
	return errors.New("not implemented")
}
