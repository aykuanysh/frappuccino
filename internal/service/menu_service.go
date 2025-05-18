package service

import (
	"fmt"
	"frappuccino/internal/dal"
	"frappuccino/models"
	"log/slog"
	"strings"
)

type MenuService struct {
	menuRepo      dal.MenuRepository
	inventoryRepo dal.InventoryRepository
}

func NewMenuService(menuRepo dal.MenuRepository, inventoryRepo dal.InventoryRepository) *MenuService {
	return &MenuService{
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

// Новый метод: соответствует интерфейсу MenuServiceInterface
func (s *MenuService) CreateMenuItem(
	name string,
	description string,
	category string,
	tags []string,
	allergens []string,
	price float64,
	metadata map[string]interface{},
	ingredients []models.MenuItemIngredient,
) (models.MenuItem, error) {
	if err := validateMenuItemInput(name, price, ingredients); err != nil {
		return models.MenuItem{}, err
	}

	for _, ingredient := range ingredients {
		_, err := s.inventoryRepo.GetInventoryItemByID(ingredient.IngredientID)
		if err != nil {
			slog.Error("Ingredient not found in inventory", "ingredient_id", ingredient.IngredientID)
			return models.MenuItem{}, fmt.Errorf("ingredient with ID %d not found in inventory", ingredient.IngredientID)
		}
	}

	newItem, err := s.menuRepo.CreateMenuItem(
		name,
		description,
		category,
		tags,
		allergens,
		price,
		metadata,
		ingredients,
	)
	if err != nil {
		slog.Error("Failed to create menu item", "error", err)
		return models.MenuItem{}, fmt.Errorf("failed to create menu item: %w", err)
	}

	slog.Info("Menu item created successfully", "menu_item_id", newItem.ID)
	return newItem, nil
}

func (s *MenuService) GetAllMenuItems() ([]models.MenuItem, error) {
	menuItems, err := s.menuRepo.LoadMenuItems()
	if err != nil {
		slog.Error("Failed to load menu items", "error", err)
		return nil, fmt.Errorf("failed to load menu items: %w", err)
	}
	return menuItems, nil
}

func (s *MenuService) GetMenuItem(itemID int) (models.MenuItem, error) {
	item, err := s.menuRepo.GetMenuItemByID(itemID)
	if err != nil {
		slog.Error("Failed to get menu item", "menu_item_id", itemID, "error", err)
		return models.MenuItem{}, fmt.Errorf("failed to get menu item with ID %d: %w", itemID, err)
	}
	return item, nil
}

func (s *MenuService) UpdateMenuItem(itemID int, updatedMenuItem models.MenuItem) (models.MenuItem, error) {
	if err := validateMenuItemInput(updatedMenuItem.Name, updatedMenuItem.Price, updatedMenuItem.Ingredients); err != nil {
		return models.MenuItem{}, err
	}

	_, err := s.menuRepo.GetMenuItemByID(itemID)
	if err != nil {
		slog.Error("Menu item not found for update", "menu_item_id", itemID)
		return models.MenuItem{}, fmt.Errorf("menu item with ID %d not found", itemID)
	}

	for _, ingredient := range updatedMenuItem.Ingredients {
		_, err := s.inventoryRepo.GetInventoryItemByID(ingredient.IngredientID)
		if err != nil {
			slog.Error("Ingredient not found in inventory", "ingredient_id", ingredient.IngredientID)
			return models.MenuItem{}, fmt.Errorf("ingredient with ID %d not found in inventory", ingredient.IngredientID)
		}
	}

	updatedItem, err := s.menuRepo.UpdateMenuItem(itemID, updatedMenuItem)
	if err != nil {
		slog.Error("Failed to update menu item", "menu_item_id", itemID, "error", err)
		return models.MenuItem{}, fmt.Errorf("failed to update menu item: %w", err)
	}

	slog.Info("Menu item updated successfully", "menu_item_id", itemID)
	return updatedItem, nil
}

func (s *MenuService) DeleteMenuItem(itemID int) error {
	_, err := s.menuRepo.GetMenuItemByID(itemID)
	if err != nil {
		slog.Error("Menu item not found for deletion", "menu_item_id", itemID, "error", err)
		return fmt.Errorf("menu item with ID %d not found", itemID)
	}

	err = s.menuRepo.DeleteMenuItem(itemID)
	if err != nil {
		slog.Error("Failed to delete menu item", "menu_item_id", itemID, "error", err)
		return fmt.Errorf("failed to delete menu item: %w", err)
	}

	slog.Info("Menu item deleted successfully", "menu_item_id", itemID)
	return nil
}

func validateMenuItemInput(name string, price float64, ingredients []models.MenuItemIngredient) error {
	if name == "" {
		return fmt.Errorf("menu item name must not be empty")
	}
	if price <= 0 {
		return fmt.Errorf("price must be greater than zero")
	}
	if len(ingredients) == 0 {
		return fmt.Errorf("menu item must contain at least one ingredient")
	}
	for _, ing := range ingredients {
		if ing.IngredientID <= 0 || ing.Quantity <= 0 {
			return fmt.Errorf("invalid ingredient: ID and quantity must be valid")
		}
	}
	return nil
}

func (s *MenuService) Search(q string, filter string, minPrice, maxPrice float64) (models.SearchResultMenu, error) {
	// Строка поиска, разбиваем на несколько слов для полнотекстового поиска
	queries := strings.Fields(q)
	searchQuery := "%" + strings.Join(queries, "%") + "%"

	// Выполняем поиск через репозиторий
	menuItemsResults, err := s.Search(searchQuery, filter, minPrice, maxPrice)
	if err != nil {
		return models.SearchResultMenu{}, err
	}

	return menuItemsResults, nil
}
