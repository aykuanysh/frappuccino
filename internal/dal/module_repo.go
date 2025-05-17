package dal

import "frappuccino/models"

type InventoryRepository interface {
	CreateInventoryItem(name string, quantity float64, unit string) (models.InventoryItem, error)
	LoadInventory() ([]models.InventoryItem, error)
	GetInventoryItemByID(itemID int) (models.InventoryItem, error)
	UpdateInventoryItem(itemID int, updatedInventoryItem models.InventoryItem) (models.InventoryItem, error)
	DeleteInventoryItem(itemID int) error
}

type MenuRepository interface {
	CreateMenuItem(name, description string, price float64, ingredients []models.MenuItemIngredient) (models.MenuItem, error)
	LoadMenuItems() ([]models.MenuItem, error)
	GetMenuItemByID(id int) (models.MenuItem, error)
	UpdateMenuItem(id int, updated models.MenuItem) (models.MenuItem, error)
	DeleteMenuItem(id int) error
}

type OrderRepository interface {
	CreateOrder(customerName, status, createdAt string, items []models.OrderItem) (models.Order, error)
	LoadOrders() ([]models.Order, error)
	GetOrderByID(orderID int) (models.Order, error)
	UpdateOrder(orderID int, updated models.Order) (models.Order, error)
	DeleteOrder(orderID int) error
	CloseOrder(orderID int) (models.Order, error)
	GetOrderedItemCounts(startDate, endDate string) (map[string]int, error)
}
