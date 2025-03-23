package service

import (
	"fmt"
	"log/slog"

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

func (service *MenuService) CreateMenuItem(itemID, name, description string, price float64, ingredients []models.MenuItemIngredient) (models.MenuItem, error) {
	if itemID == "" || name == "" || price <= 0 {
		return models.MenuItem{}, fmt.Errorf("invalid input for menu item")
	}

	_, err := service.menuRepo.GetMenuItemByID(itemID)
	if err == nil {
		slog.Error("Attempted to create duplicate menu item", "menu_item_id", itemID)
		return models.MenuItem{}, fmt.Errorf("menu item with ID %s already exists", itemID)
	}

	for _, ingredient := range ingredients {
		_, err := service.inventoryRepo.GetInventoryItemByID(ingredient.IngredientID)
		if err != nil {
			slog.Error("Ingredient not found in inventory", "ingredient_id", ingredient.IngredientID)
			return models.MenuItem{}, fmt.Errorf("ingredient with ID %s not found in inventory", ingredient.IngredientID)
		}
	}

	newItem, err := service.menuRepo.CreateMenuItem(itemID, name, description, price, ingredients)
	if err != nil {
		slog.Error("Failed to create menu item", "menu_item_id", itemID, "error", err)
		return models.MenuItem{}, fmt.Errorf("failed to create menu item: %w", err)
	}

	slog.Info("Menu item created successfully", "menu_item_id", newItem.ID)
	return newItem, nil
}

func (service *MenuService) GetAllMenuItems() ([]models.MenuItem, error) {
	menuItems, err := service.menuRepo.LoadMenuItems()
	if err != nil {
		slog.Error("Failed to load menu items", "error", err)
		return nil, fmt.Errorf("failed to load menu items: %w", err)
	}
	return menuItems, nil
}

func (service *MenuService) GetMenuItem(itemID string) (models.MenuItem, error) {
	item, err := service.menuRepo.GetMenuItemByID(itemID)
	if err != nil {
		slog.Error("Failed to get menu item", "menu_item_id", itemID, "error", err)
		return models.MenuItem{}, fmt.Errorf("failed to get menu item with ID %s: %w", itemID, err)
	}
	return item, nil
}

func (service *MenuService) UpdateMenuItem(itemID string, updatedMenuItem models.MenuItem) (models.MenuItem, error) {
	if updatedMenuItem.Name == "" || updatedMenuItem.Price <= 0 {
		return models.MenuItem{}, fmt.Errorf("invalid data for updating menu item")
	}

	existingItem, err := service.menuRepo.GetMenuItemByID(itemID)
	if err != nil {
		slog.Error("Menu item not found for update", "menu_item_id", itemID)
		return models.MenuItem{}, fmt.Errorf("menu item with ID %s not found", itemID)
	}

	for _, ingredient := range updatedMenuItem.Ingredients {
		_, err := service.inventoryRepo.GetInventoryItemByID(ingredient.IngredientID)
		if err != nil {
			slog.Error("Ingredient not found in inventory", "ingredient_id", ingredient.IngredientID)
			return models.MenuItem{}, fmt.Errorf("ingredient with ID %s not found in inventory", ingredient.IngredientID)
		}
	}

	updatedMenuItem.ID = existingItem.ID
	updatedItem, err := service.menuRepo.UpdateMenuItem(itemID, updatedMenuItem)
	if err != nil {
		slog.Error("Failed to update menu item", "menu_item_id", itemID, "error", err)
		return models.MenuItem{}, fmt.Errorf("failed to update menu item: %w", err)
	}

	slog.Info("Menu item updated successfully", "menu_item_id", itemID)
	return updatedItem, nil
}

func (service *MenuService) DeleteMenuItem(itemID string) error {
	_, err := service.menuRepo.GetMenuItemByID(itemID)
	if err != nil {
		slog.Error("Menu item not found for deletion", "menu_item_id", itemID, "error", err)
		return fmt.Errorf("menu item with ID %s not found", itemID)
	}

	err = service.menuRepo.DeleteMenuItem(itemID)
	if err != nil {
		slog.Error("Failed to delete menu item", "menu_item_id", itemID, "error", err)
		return fmt.Errorf("failed to delete menu item: %w", err)
	}

	slog.Info("Menu item deleted successfully", "menu_item_id", itemID)
	return nil
}
