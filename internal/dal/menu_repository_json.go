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

type MenuRepo struct {
	jsonPath string
}

func NewMenuRepo(dataDir string) *MenuRepo {
	return &MenuRepo{jsonPath: filepath.Join(dataDir, "menu_items.json")}
}

func (repo *MenuRepo) CreateMenuItem(itemID, name, description string, price float64, ingredients []models.MenuItemIngredient) (models.MenuItem, error) {
	menuItems, err := repo.LoadMenuItems()
	if err != nil {
		slog.Error("Failed to load menu items", "error", err)
		return models.MenuItem{}, fmt.Errorf("failed to load menu items: %v", err)
	}

	for _, item := range menuItems {
		if item.ID == itemID {
			slog.Error("Menu item already exists", "ingredient_id", itemID)
			return models.MenuItem{}, fmt.Errorf("menu item with ID %s already exists", itemID)
		}
	}

	newMenuItem := models.MenuItem{
		ID:          itemID,
		Name:        name,
		Description: description,
		Price:       price,
		Ingredients: ingredients,
	}

	menuItems = append(menuItems, newMenuItem)

	err = repo.SaveMenuItems(menuItems)
	if err != nil {
		slog.Error("Failed to save new menu item", "error", err)
		return models.MenuItem{}, fmt.Errorf("failed to save new menu item: %v", err)
	}

	slog.Info("Menu item created", "menu_item_id", newMenuItem.ID, "name", newMenuItem.Name)
	return newMenuItem, nil
}

func (repo *MenuRepo) LoadMenuItems() ([]models.MenuItem, error) {
	file, err := os.Open(repo.jsonPath)
	if err != nil {
		slog.Error("Failed to open the `menu_items.json` file")
		return nil, fmt.Errorf("failed to open the `menu_items.json` file: %v", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			slog.Error("Failed to close `menu_items.json` file", "error", err)
		}
	}()

	var menuItems []models.MenuItem
	err = json.NewDecoder(file).Decode(&menuItems)
	if err != nil && err != io.EOF {
		slog.Error("Failed to decode the `menu_items.json`", "error", err)
		return nil, fmt.Errorf("failed to decode `menu_items.json`: %v", err)
	}
	return menuItems, nil
}

func (repo *MenuRepo) GetMenuItemByID(itemID string) (models.MenuItem, error) {
	menuItems, err := repo.LoadMenuItems()
	if err != nil {
		slog.Error("Failed to load menu items", "error", err)
		return models.MenuItem{}, fmt.Errorf("failed to load menu items: %v", err)
	}

	for _, item := range menuItems {
		if item.ID == itemID {
			return item, nil
		}
	}

	slog.Error("Menu item not found", "menu_item_id", itemID)
	return models.MenuItem{}, fmt.Errorf("menu item with ID %s not found", itemID)
}

func (repo *MenuRepo) UpdateMenuItem(itemID string, updatedMenuItem models.MenuItem) (models.MenuItem, error) {
	menuItems, err := repo.LoadMenuItems()
	if err != nil {
		slog.Error("Failed to load menu items", "error", err)
		return models.MenuItem{}, fmt.Errorf("failed to load menu items: %v", err)
	}

	var itemFound bool
	for i, menuItem := range menuItems {
		if menuItem.ID == itemID {
			menuItems[i] = updatedMenuItem
			itemFound = true
			break
		}
	}

	if !itemFound {
		slog.Error("Menu item not found", "menu_item_id", itemID)
		return models.MenuItem{}, fmt.Errorf("menu item with ID %s not found", itemID)
	}

	err = repo.SaveMenuItems(menuItems)
	if err != nil {
		slog.Error("Failed to save updated menu item", "error", err)
		return models.MenuItem{}, fmt.Errorf("failed to save updated menu item: %v", err)
	}

	slog.Info("Menu item was updated successfully", "menu_item_id", itemID)
	return updatedMenuItem, nil
}

func (repo *MenuRepo) DeleteMenuItem(itemID string) error {
	menuItems, err := repo.LoadMenuItems()
	if err != nil {
		slog.Error("Failed to load menu items", "error", err)
		return fmt.Errorf("failed to load menu items: %v", err)
	}

	var isFound bool
	var updatedMenuItems []models.MenuItem
	for _, menuItem := range menuItems {
		if menuItem.ID == itemID {
			isFound = true
			continue
		}
		updatedMenuItems = append(updatedMenuItems, menuItem)
	}

	if !isFound {
		slog.Error("Menu item not found", "menu_item_id", itemID)
		return fmt.Errorf("menu item with ID %s not found", itemID)
	}

	err = repo.SaveMenuItems(updatedMenuItems)
	if err != nil {
		slog.Error("Failed to save the updated menu items after deletion", "error", err)
		return fmt.Errorf("failed to save the updated menu items after deletion: %v", err)
	}

	slog.Info("Menu item deleted successfully", "menu_item_id", itemID)
	return nil
}

func (repo *MenuRepo) SaveMenuItems(menuItems []models.MenuItem) error {
	file, err := os.Create(repo.jsonPath)
	if err != nil {
		slog.Error("Failed to create a new `menu_items.json` file", "error", err)
		return fmt.Errorf("failed to create a new `menu_items.json` file: %v", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			slog.Error("Failed to close `menu_items.json` file", "error", err)
		}
	}()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(menuItems)
	if err != nil {
		slog.Error("Failed to encode the data to `menu_items.json`", "error", err)
		return fmt.Errorf("failed to encode the data to `menu_items.json`: %v", err)
	}

	return nil
}
