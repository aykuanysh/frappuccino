package service

import "frappuccino/models"

type InventoryServiceInterface interface {
	CreateInventoryItem(newItem models.InventoryItem) (models.InventoryItem, error)
	GetAllInventoryItems() ([]models.InventoryItem, error)
	GetInventoryItem(itemID string) (models.InventoryItem, error)
	UpdateInventoryItem(itemID string, updatedItem models.InventoryItem) (models.InventoryItem, error)
	DeleteInventoryItem(itemID string) error
}

type MenuServiceInterface interface {
	CreateMenuItem(newItem models.MenuItem) (models.MenuItem, error)
	GetAllMenuItems() ([]models.MenuItem, error)
	GetMenuItem(itemID string) (models.MenuItem, error)
	UpdateMenuItem(itemID string, updatedMenuItem models.MenuItem) (models.MenuItem, error)
	DeleteMenuItem(itemID string) error
}

type OrderServiceInterface interface {
	CreateOrder(customerName string, items []models.OrderItem) (models.Order, error)
	GetAllOrders() ([]models.Order, error)
	GetOrderByID(orderID string) (models.Order, error)
	UpdateOrder(orderID string, updatedOrder models.Order) (models.Order, error)
	DeleteOrder(orderID string) error
	CloseOrder(orderID string) (models.Order, error)
}

type ReportServiceInterface interface {
	GetTotalSales() (float64, error)
	GetPopularMenuItems() (map[string]int, error)
	GetNumberOfOrderedItems(startDate, endDate string) (map[string]int, error)
}
