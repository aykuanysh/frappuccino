package service

import "frappuccino/models"

type InventoryServiceInterface interface {
	CreateInventoryItem(newItem models.InventoryItem) (models.InventoryItem, error)
	GetAllInventoryItems() ([]models.InventoryItem, error)
	GetInventoryItem(itemID int) (models.InventoryItem, error)
	UpdateInventoryItem(itemID int, updatedItem models.InventoryItem) (models.InventoryItem, error)
	DeleteInventoryItem(itemID int) error
}

type MenuServiceInterface interface {
	CreateMenuItem(
		name string,
		description string,
		category string,
		tags []string,
		allergens []string,
		price float64,
		metadata map[string]interface{},
		ingredients []models.MenuItemIngredient,
	) (models.MenuItem, error)

	GetAllMenuItems() ([]models.MenuItem, error)
	GetMenuItem(id int) (models.MenuItem, error)
	UpdateMenuItem(id int, item models.MenuItem) (models.MenuItem, error)
	DeleteMenuItem(id int) error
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
