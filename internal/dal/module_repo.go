package dal

import "frappuccino/models"

type InventoryRepository interface {
	CreateInventoryItem(ingredientID, name string, quantity float64, unit string) (models.InventoryItem, error)
	LoadInventory() ([]models.InventoryItem, error)
	GetInventoryItemByID(itemID string) (models.InventoryItem, error)
	UpdateInventoryItem(itemID string, updatedInventoryItem models.InventoryItem) (models.InventoryItem, error)
	DeleteInventoryItem(itemID string) error
}

type MenuRepository interface {
	CreateMenuItem(itemID, name, description string, price float64, ingredients []models.MenuItemIngredient) (models.MenuItem, error)
	LoadMenuItems() ([]models.MenuItem, error)
	GetMenuItemByID(menuItemID string) (models.MenuItem, error)
	UpdateMenuItem(itemID string, updatedMenuItem models.MenuItem) (models.MenuItem, error)
	DeleteMenuItem(itemID string) error
	SaveMenuItems([]models.MenuItem) error
}

type OrderRepository interface {
	CreateOrder(customerName, status, createdAt string, items []models.OrderItem) (models.Order, error)
	LoadOrders() ([]models.Order, error)
	GetOrderByID(orderID string) (models.Order, error)
	UpdateOrder(orderID string, updatedOrder models.Order) (models.Order, error)
	DeleteOrder(orderID string) error
	CloseOrder(orderID string) (models.Order, error)
	SaveOrders(orders []models.Order) error
}
