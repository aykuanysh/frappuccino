package service

import (
	"fmt"
	"log/slog"
	"time"

	"git.platform.alem.school/amibragim/hot-coffee/internal/dal"

	"git.platform.alem.school/amibragim/hot-coffee/models"
)

type OrderService struct {
	repo          dal.OrderRepository
	menuRepo      dal.MenuRepository
	inventoryRepo dal.InventoryRepository
}

func NewOrderService(repo dal.OrderRepository, menuRepo dal.MenuRepository, inventoryRepo dal.InventoryRepository) *OrderService {
	return &OrderService{
		repo:          repo,
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (service *OrderService) CreateOrder(customerName string, items []models.OrderItem) (models.Order, error) {
	if err := validateOrderInput(customerName, items); err != nil {
		return models.Order{}, err
	}

	// Validate that all ordered products exist in the menu
	menuItems := make(map[string]models.MenuItem)
	for _, item := range items {
		menuItem, err := service.menuRepo.GetMenuItemByID(item.ProductID)
		if err != nil {
			slog.Error("Menu item not found", "product_id", item.ProductID)
			return models.Order{}, fmt.Errorf("menu item with ID %s not found", item.ProductID)
		}
		menuItems[item.ProductID] = menuItem
	}

	// Calculate the required quantity of each ingredient
	requiredIngredients := make(map[string]float64)
	for _, item := range items {
		menuItem := menuItems[item.ProductID]
		for _, ingredient := range menuItem.Ingredients {
			requiredIngredients[ingredient.IngredientID] += ingredient.Quantity * float64(item.Quantity)
		}
	}

	// Check if there is enough stock for each ingredient
	for ingredientID, requiredQty := range requiredIngredients {
		inventoryItem, err := service.inventoryRepo.GetInventoryItemByID(ingredientID)
		if err != nil {
			slog.Error("Ingredient not found in inventory", "ingredient_id", ingredientID)
			return models.Order{}, fmt.Errorf("ingredient with ID %s not found in inventory", ingredientID)
		}
		if inventoryItem.Quantity < requiredQty {
			slog.Error("Not enough inventory for ingredient", "ingredient_id", ingredientID, "required", requiredQty, "available", inventoryItem.Quantity)
			return models.Order{}, fmt.Errorf("not enough stock for ingredient %s", ingredientID)
		}
	}

	// Deduct ingredient quantities from inventory
	for ingredientID, requiredQty := range requiredIngredients {
		inventoryItem, _ := service.inventoryRepo.GetInventoryItemByID(ingredientID)
		inventoryItem.Quantity -= requiredQty
		_, err := service.inventoryRepo.UpdateInventoryItem(ingredientID, inventoryItem)
		if err != nil {
			slog.Error("Failed to update inventory item", "ingredient_id", ingredientID, "error", err)
			return models.Order{}, fmt.Errorf("failed to update inventory item: %w", err)
		}
	}

	// Create the order
	createdAt := time.Now().Format("2006-01-02 15:04:05")
	newOrder, err := service.repo.CreateOrder(customerName, "open", createdAt, items)
	if err != nil {
		slog.Error("Failed to create order", "error", err)
		return models.Order{}, fmt.Errorf("failed to create order: %w", err)
	}

	slog.Info("Order created successfully", "order_id", newOrder.ID, "customer_name", customerName)
	return newOrder, nil
}

func (service *OrderService) GetAllOrders() ([]models.Order, error) {
	orders, err := service.repo.LoadOrders()
	if err != nil {
		slog.Error("Failed to load orders", "error", err)
		return nil, fmt.Errorf("failed to load orders: %w", err)
	}

	return orders, nil
}

func (service *OrderService) GetOrderByID(orderID string) (models.Order, error) {
	order, err := service.repo.GetOrderByID(orderID)
	if err != nil {
		slog.Error("Failed to get order by ID", "order_id", orderID, "error", err)
		return models.Order{}, fmt.Errorf("failed to get order with ID %s: %w", orderID, err)
	}

	return order, nil
}

func (service *OrderService) UpdateOrder(orderID string, updatedOrder models.Order) (models.Order, error) {
	if err := validateOrderInput(updatedOrder.CustomerName, updatedOrder.Items); err != nil {
		return models.Order{}, err
	}

	_, err := service.repo.GetOrderByID(orderID)
	if err != nil {
		slog.Error("Order not found for update", "order_id", orderID)
		return models.Order{}, fmt.Errorf("order with ID %s not found", orderID)
	}

	for _, item := range updatedOrder.Items {
		_, err := service.menuRepo.GetMenuItemByID(item.ProductID)
		if err != nil {
			slog.Error("Menu item not found", "product_id", item.ProductID)
			return models.Order{}, fmt.Errorf("menu item with ID %s not found", item.ProductID)
		}
	}

	updatedOrder.ID = orderID
	updatedOrder, err = service.repo.UpdateOrder(orderID, updatedOrder)
	if err != nil {
		slog.Error("Failed to update order", "order_id", orderID, "error", err)
		return models.Order{}, fmt.Errorf("failed to update order: %w", err)
	}

	slog.Info("Order updated successfully", "order_id", orderID)
	return updatedOrder, nil
}

func (service *OrderService) DeleteOrder(orderID string) error {
	if orderID == "" {
		return fmt.Errorf("order ID must not be empty")
	}

	_, err := service.repo.GetOrderByID(orderID)
	if err != nil {
		slog.Error("Order not found for deletion", "order_id", orderID, "error", err)
		return fmt.Errorf("order with ID %s not found", orderID)
	}

	err = service.repo.DeleteOrder(orderID)
	if err != nil {
		slog.Error("Failed to delete order", "order_id", orderID, "error", err)
		return fmt.Errorf("failed to delete order: %w", err)
	}

	slog.Info("Order deleted successfully", "order_id", orderID)
	return nil
}

func (service *OrderService) CloseOrder(orderID string) (models.Order, error) {
	if orderID == "" {
		return models.Order{}, fmt.Errorf("order ID must not be empty")
	}

	order, err := service.repo.GetOrderByID(orderID)
	if err != nil {
		slog.Error("Order not found for closing", "order_id", orderID, "error", err)
		return models.Order{}, fmt.Errorf("order with ID %s not found", orderID)
	}

	order.Status = "closed"
	updatedOrder, err := service.repo.UpdateOrder(orderID, order)
	if err != nil {
		slog.Error("Failed to close order", "order_id", orderID, "error", err)
		return models.Order{}, fmt.Errorf("failed to close order: %w", err)
	}

	slog.Info("Order closed successfully", "order_id", orderID)
	return updatedOrder, nil
}

func validateOrderInput(customerName string, items []models.OrderItem) error {
	if customerName == "" {
		return fmt.Errorf("customer name must not be empty")
	}
	if len(items) == 0 {
		return fmt.Errorf("order must contain at least one item")
	}
	for _, item := range items {
		if item.ProductID == "" || item.Quantity <= 0 {
			return fmt.Errorf("each order item must have valid product ID and quantity > 0")
		}
	}
	return nil
}
