package service

import "git.platform.alem.school/amibragim/hot-coffee/models"

type OrderServiceInterface interface {
	CreateOrder(customerName string, items []models.OrderItem) (*models.Order, error)
	GetAllOrders() ([]*models.Order, error)
	GetOrderByID(orderID string) (*models.Order, error)
	UpdateOrder(orderID string, updatedOrder *models.Order) (*models.Order, error)
	DeleteOrder(orderID string) error
	CloseOrder(orderID string) (*models.Order, error)
}
