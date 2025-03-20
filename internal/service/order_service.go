package service

import (
	"fmt"

	"git.platform.alem.school/amibragim/hot-coffee/models"
)

type OrderService struct{}

var OrderServiceInstance = &OrderService{}

func (s *OrderService) CreateOrder(order *models.Order) error {
	return nil
}

func (s *OrderService) GetAllOrders() ([]models.Order, error) {
	return []models.Order{}, nil
}

func (s *OrderService) GetOrderByID(id string) (*models.Order, error) {
	return nil, fmt.Errorf("not implemented yet")
}

func (s *OrderService) UpdateOrder(id string, updatedOrder *models.Order) error {
	return nil
}

func (s *OrderService) DeleteOrder(id string) error {
	return nil
}

func (s *OrderService) CloseOrder(id string) error {
	return nil
}
