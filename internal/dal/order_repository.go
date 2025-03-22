package dal

import "git.platform.alem.school/amibragim/hot-coffee/models"

type OrderRepository interface {
	CreateOrder(customerName, status, createdAt string, items []models.OrderItem) (models.Order, error)
	LoadOrders() ([]models.Order, error)
	GetOrderByID(orderID string) (models.Order, error)
	UpdateOrder(orderID string, updatedOrder models.Order) (models.Order, error)
	DeleteOrder(orderID string) error
	CloseOrder(orderID string) (models.Order, error)
	SaveOrders(orders []models.Order) error
}
