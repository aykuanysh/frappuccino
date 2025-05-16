package service

import "frappuccino/models"

type OrderServiceInterface interface {
	CreateOrder(customerName string, items []models.OrderItem) (models.Order, error)
	GetAllOrders() ([]models.Order, error)
	GetOrderByID(orderID string) (models.Order, error)
	UpdateOrder(orderID string, updatedOrder models.Order) (models.Order, error)
	DeleteOrder(orderID string) error
	CloseOrder(orderID string) (models.Order, error)
}
