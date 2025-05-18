package service

import (
	"frappuccino/models"
	"time"
)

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
	Search(q string, filter string, minPrice, maxPrice float64) (models.SearchResultMenu, error)
}

type OrderServiceInterface interface {
	CreateOrder(customerName string, status string, createdAt time.Time, items []models.OrderItem) (models.Order, error)
	GetAllOrders() ([]models.Order, error)
	GetOrderByID(orderID int) (models.Order, error)
	UpdateOrder(orderID int, updatedOrder models.Order) (models.Order, error)
	DeleteOrder(orderID int) error
	CloseOrder(orderID int) (models.Order, error)

	// Добавляем метод для полнотекстового поиска
	Search(q string, filter string, minPrice, maxPrice float64) ([]models.SearchResultOrder, error)
}

type ReportServiceInterface interface {
	GetTotalSales() (float64, error)
	GetPopularMenuItems() (map[string]int, error)
	GetNumberOfOrderedItems(startDate, endDate string) (map[string]int, error)
	Search(q string, filter string, minPrice, maxPrice float64) (models.SearchResults, error)
}
