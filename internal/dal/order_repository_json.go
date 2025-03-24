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

type OrderRepo struct {
	jsonPath string
}

func NewOrderRepo(dataDir string) *OrderRepo {
	return &OrderRepo{jsonPath: filepath.Join(dataDir, "orders.json")}
}

func (repo *OrderRepo) CreateOrder(customerName, status, createdAt string, items []models.OrderItem) (models.Order, error) {
	orders, err := repo.LoadOrders()
	if err != nil {
		slog.Error("Failed to load orders", "error", err)
		return models.Order{}, fmt.Errorf("failed to load orders: %v", err)
	}

	orderNumber := 0
	for _, order := range orders {
		var num int
		if _, err := fmt.Sscanf(order.ID, "order_%d", &num); err == nil && num > orderNumber {
			orderNumber = num
		}
	}
	orderNumber++

	newOrder := models.Order{
		ID:           fmt.Sprintf("order_%d", orderNumber),
		CustomerName: customerName,
		Items:        items,
		Status:       status,
		CreatedAt:    createdAt,
	}

	orders = append(orders, newOrder)

	err = repo.SaveOrders(orders)
	if err != nil {
		slog.Error("Failed to save new order", "error", err)
		return models.Order{}, fmt.Errorf("failed to save new order: %v", err)
	}

	slog.Info("Order created", "order_id", newOrder.ID, "customer_name", newOrder.CustomerName)
	return newOrder, nil
}

func (repo *OrderRepo) LoadOrders() ([]models.Order, error) {
	file, err := os.Open(repo.jsonPath)
	if err != nil {
		slog.Error("Failed to open the `orders.json` file")
		return nil, fmt.Errorf("failed to open the `orders.json` file: %v", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			slog.Error("Failed to close `orders.json` file", "error", err)
		}
	}()

	var orders []models.Order
	err = json.NewDecoder(file).Decode(&orders)
	if err != nil && err != io.EOF {
		slog.Error("Failed to decode the `orders.json`", "error", err)
		return nil, fmt.Errorf("failed to decode `orders.json`: %v", err)
	}

	return orders, nil
}

func (repo *OrderRepo) GetOrderByID(orderID string) (models.Order, error) {
	orders, err := repo.LoadOrders()
	if err != nil {
		slog.Error("Failed to load orders", "error", err)
		return models.Order{}, fmt.Errorf("failed to load orders: %v", err)
	}

	for _, order := range orders {
		if order.ID == orderID {
			return order, nil
		}
	}

	slog.Error("Order not found", "order_id", orderID)
	return models.Order{}, fmt.Errorf("order with ID %s not found", orderID)
}

func (repo *OrderRepo) UpdateOrder(orderID string, updatedOrder models.Order) (models.Order, error) {
	orders, err := repo.LoadOrders()
	if err != nil {
		slog.Error("Failed to load orders", "error", err)
		return models.Order{}, fmt.Errorf("failed to load orders: %v", err)
	}
	updatedOrder.ID = orderID

	var orderFound bool
	for i, order := range orders {
		if order.ID == orderID {
			orders[i] = updatedOrder
			orderFound = true
			break
		}
	}

	if !orderFound {
		slog.Error("Order not found for update", "order_id", orderID)
		return models.Order{}, fmt.Errorf("order with ID %s not found", orderID)
	}

	err = repo.SaveOrders(orders)
	if err != nil {
		slog.Error("Failed to save updated order", "error", err)
		return models.Order{}, fmt.Errorf("failed to save updated order: %v", err)
	}

	slog.Info("Order updated successfully", "order_id", orderID)
	return updatedOrder, nil
}

func (repo *OrderRepo) DeleteOrder(orderID string) error {
	orders, err := repo.LoadOrders()
	if err != nil {
		slog.Error("Failed to load orders", "error", err)
		return fmt.Errorf("failed to load orders: %v", err)
	}

	var orderFound bool
	var updatedOrders []models.Order
	for _, order := range orders {
		if order.ID == orderID {
			orderFound = true
			continue
		}
		updatedOrders = append(updatedOrders, order)
	}

	if !orderFound {
		slog.Error("Order not found for deletion", "order_id", orderID)
		return fmt.Errorf("order with ID %s not found", orderID)
	}

	err = repo.SaveOrders(updatedOrders)
	if err != nil {
		slog.Error("Failed to save the updated orders after deletion", "error", err)
		return fmt.Errorf("failed to save the updated orders after deletion: %v", err)
	}

	slog.Info("Order deleted successfully", "order_id", orderID)
	return nil
}

func (repo *OrderRepo) CloseOrder(orderID string) (models.Order, error) {
	orders, err := repo.LoadOrders()
	if err != nil {
		slog.Error("Failed to load orders", "error", err)
		return models.Order{}, fmt.Errorf("failed to load orders: %v", err)
	}

	var orderFound bool
	var id int
	for j, order := range orders {
		if order.ID == orderID {
			orders[j].Status = "closed"
			id = j
			orderFound = true
			break
		}
	}

	if !orderFound {
		slog.Error("Order not found for closing", "order_id", orderID)
		return models.Order{}, fmt.Errorf("order with ID %s not found", orderID)
	}

	err = repo.SaveOrders(orders)
	if err != nil {
		slog.Error("Failed to save closed order", "error", err)
		return models.Order{}, err
	}

	slog.Info("Order closed", "order_id", orderID)
	return orders[id], nil
}

func (repo *OrderRepo) SaveOrders(orders []models.Order) error {
	file, err := os.Create(repo.jsonPath)
	if err != nil {
		slog.Error("Failed to create a new `orders.json` file", "error", err)
		return fmt.Errorf("failed to create a new `orders.json` file: %v", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			slog.Error("Failed to close `orders.json` file", "error", err)
		}
	}()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(orders)
	if err != nil {
		slog.Error("Failed to encode the data to `orders.json`", "error", err)
		return fmt.Errorf("failed to encode the data to `orders.json`: %v", err)
	}

	return nil
}
