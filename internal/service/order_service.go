package service

import "git.platform.alem.school/amibragim/hot-coffee/models"

type OrderService struct{}

var OrderServiceInstance = &OrderService{}

func (s *OrderService) CreateOrder(order *models.Order) error {
	return nil
}

func (s *OrderService) GetAllOrders() ([]models.Order, error) {
	return []models.Order{}, nil
}
