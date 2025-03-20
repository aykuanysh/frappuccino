package service

import "git.platform.alem.school/amibragim/hot-coffee/models"

type OrderService struct{}

func (s *OrderService) CreateOrder(order *models.Order) error {
	return nil
}

var OrderServiceInstance = &OrderService{}
