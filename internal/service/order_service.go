package service

import (
	"fmt"
	"frappuccino/internal/dal"
	"frappuccino/models"
	"log/slog"
	"time"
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

func (s *OrderService) CreateOrder(customerName, status string, createdAt time.Time, items []models.OrderItem) (models.Order, error) {
	if err := validateOrderInput(customerName, items); err != nil {
		return models.Order{}, err
	}

	menuItems := make(map[int]models.MenuItem)
	for _, item := range items {
		menuItem, err := s.menuRepo.GetMenuItemByID(item.ProductID)
		if err != nil {
			slog.Error("Menu item not found", "product_id", item.ProductID)
			return models.Order{}, fmt.Errorf("menu item with ID %d not found", item.ProductID)
		}
		menuItems[item.ProductID] = menuItem
	}

	// Проверка и подготовка ингредиентов
	requiredIngredients := make(map[int]int)
	for _, item := range items {
		menuItem := menuItems[item.ProductID]
		for _, ing := range menuItem.Ingredients {
			requiredIngredients[ing.IngredientID] += int(ing.Quantity) * item.Quantity
		}
	}

	for ingredientID, requiredQty := range requiredIngredients {
		inventoryItem, err := s.inventoryRepo.GetInventoryItemByID(ingredientID)
		if err != nil {
			slog.Error("Ingredient not found", "ingredient_id", ingredientID)
			return models.Order{}, fmt.Errorf("ingredient with ID %d not found", ingredientID)
		}
		if inventoryItem.Quantity < requiredQty {
			slog.Error("Insufficient inventory", "ingredient_id", ingredientID, "required", requiredQty, "available", inventoryItem.Quantity)
			return models.Order{}, fmt.Errorf("not enough stock for ingredient %d", ingredientID)
		}
	}

	// Обновление остатков
	for ingredientID, requiredQty := range requiredIngredients {
		inventoryItem, _ := s.inventoryRepo.GetInventoryItemByID(ingredientID)
		inventoryItem.Quantity -= requiredQty
		if _, err := s.inventoryRepo.UpdateInventoryItem(ingredientID, inventoryItem); err != nil {
			slog.Error("Failed to update inventory", "ingredient_id", ingredientID, "error", err)
			return models.Order{}, fmt.Errorf("failed to update inventory item: %w", err)
		}
	}

	// Установка цен и кастомизаций в OrderItem
	for i, item := range items {
		menuItem := menuItems[item.ProductID]
		items[i].PriceAtOrder = menuItem.Price
		// items[i].Customization = map[string]interface{}{} // если нужно по умолчанию
	}

	order, err := s.repo.CreateOrder(customerName, status, createdAt, items)
	if err != nil {
		slog.Error("Failed to create order", "error", err)
		return models.Order{}, fmt.Errorf("failed to create order: %w", err)
	}

	slog.Info("Order created successfully", "order_id", order.ID)
	return order, nil
}

func (s *OrderService) GetAllOrders() ([]models.Order, error) {
	orders, err := s.repo.LoadOrders()
	if err != nil {
		slog.Error("Failed to load orders", "error", err)
		return nil, fmt.Errorf("failed to load orders: %w", err)
	}
	return orders, nil
}

func (s *OrderService) GetOrderByID(orderID int) (models.Order, error) {
	order, err := s.repo.GetOrderByID(orderID)
	if err != nil {
		slog.Error("Failed to get order", "order_id", orderID, "error", err)
		return models.Order{}, fmt.Errorf("failed to get order with ID %d: %w", orderID, err)
	}
	return order, nil
}

func (s *OrderService) UpdateOrder(orderID int, updated models.Order) (models.Order, error) {
	if err := validateOrderInput(updated.CustomerName, updated.Items); err != nil {
		return models.Order{}, err
	}

	_, err := s.repo.GetOrderByID(orderID)
	if err != nil {
		slog.Error("Order not found for update", "order_id", orderID)
		return models.Order{}, fmt.Errorf("order with ID %d not found", orderID)
	}

	// Можно также пересчитать PriceAtOrder тут, если нужно.

	updated.ID = orderID
	updatedOrder, err := s.repo.UpdateOrder(orderID, updated)
	if err != nil {
		slog.Error("Failed to update order", "order_id", orderID, "error", err)
		return models.Order{}, fmt.Errorf("failed to update order: %w", err)
	}

	slog.Info("Order updated", "order_id", orderID)
	return updatedOrder, nil
}

func (s *OrderService) DeleteOrder(orderID int) error {
	_, err := s.repo.GetOrderByID(orderID)
	if err != nil {
		slog.Error("Order not found for deletion", "order_id", orderID)
		return fmt.Errorf("order with ID %d not found", orderID)
	}

	if err := s.repo.DeleteOrder(orderID); err != nil {
		slog.Error("Failed to delete order", "order_id", orderID, "error", err)
		return fmt.Errorf("failed to delete order: %w", err)
	}

	slog.Info("Order deleted", "order_id", orderID)
	return nil
}

func (s *OrderService) CloseOrder(orderID int) (models.Order, error) {
	order, err := s.repo.GetOrderByID(orderID)
	if err != nil {
		slog.Error("Order not found for closing", "order_id", orderID, "error", err)
		return models.Order{}, fmt.Errorf("order with ID %d not found", orderID)
	}

	order.Status = "CLOSED"
	updated, err := s.repo.UpdateOrder(orderID, order)
	if err != nil {
		slog.Error("Failed to close order", "order_id", orderID, "error", err)
		return models.Order{}, fmt.Errorf("failed to close order: %w", err)
	}

	slog.Info("Order closed", "order_id", orderID)
	return updated, nil
}

func validateOrderInput(customerName string, items []models.OrderItem) error {
	if customerName == "" {
		return fmt.Errorf("customer name must not be empty")
	}
	if len(items) == 0 {
		return fmt.Errorf("order must contain at least one item")
	}
	for _, item := range items {
		if item.ProductID <= 0 || item.Quantity <= 0 {
			return fmt.Errorf("each order item must have valid product ID and quantity > 0")
		}
	}
	return nil
}
