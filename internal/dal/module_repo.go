package dal

import (
	"frappuccino/models"
	"time"
)

type InventoryRepository interface {
	CreateInventoryItem(name string, quantity int, unit string) (models.InventoryItem, error)
	LoadInventory() ([]models.InventoryItem, error)
	GetInventoryItemByID(itemID int) (models.InventoryItem, error)
	UpdateInventoryItem(itemID int, updatedInventoryItem models.InventoryItem) (models.InventoryItem, error)
	DeleteInventoryItem(itemID int) error
}

type MenuRepository interface {
	CreateMenuItem(name, description, category string, tags, allergens []string, price float64, metadata map[string]interface{}, ingredients []models.MenuItemIngredient) (models.MenuItem, error)
	LoadMenuItems() ([]models.MenuItem, error)
	GetMenuItemByID(id int) (models.MenuItem, error)
	UpdateMenuItem(id int, updated models.MenuItem) (models.MenuItem, error)
	DeleteMenuItem(id int) error
	Search(q, filter string, minPrice, maxPrice float64) ([]models.SearchResultMenu, error)
}

type OrderRepository interface {
	CreateOrder(customerName string, status string, createdAt time.Time, items []models.OrderItem) (models.Order, error)
	LoadOrders() ([]models.Order, error)
	GetOrderByID(orderID int) (models.Order, error)
	UpdateOrder(orderID int, updated models.Order) (models.Order, error)
	DeleteOrder(orderID int) error
	CloseOrder(orderID int) (models.Order, error)
	GetOrderedItemCounts(startDate, endDate string) (map[string]int, error)
	Search(q, filter string, minPrice, maxPrice float64) ([]models.SearchResultOrder, error)
}
