package service

import (
	"errors"

	"git.platform.alem.school/amibragim/hot-coffee/internal/dal"

	"git.platform.alem.school/amibragim/hot-coffee/models"
)

type OrderService struct {
	repo          dal.OrderRepository
	menuRepo      dal.MenuRepository
	inventoryRepo dal.InventoryRepository
}

func NewOrderService(repo dal.OrderRepository, menuRepo dal.MenuRepository, inventoryRepo dal.InventoryRepository) *OrderService {
	return &OrderService{
		repo:          repo,
		menuRepo:      menuRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (service *OrderService) CreateOrder(customerName string, items []models.OrderItem) (models.Order, error) {
	return models.Order{}, errors.New("not implemented")
}

func (service *OrderService) GetAllOrders() ([]models.Order, error) {
	return []models.Order{}, nil
}

func (service *OrderService) GetOrderByID(orderID string) (models.Order, error) {
	return models.Order{}, errors.New("not implemented")
}

func (service *OrderService) UpdateOrder(orderID string, updatedOrder models.Order) (models.Order, error) {
	return models.Order{}, errors.New("not implemented")
}

func (service *OrderService) DeleteOrder(orderID string) error {
	return errors.New("not implemented")
}

func (service *OrderService) CloseOrder(orderID string) (models.Order, error) {
	return models.Order{}, errors.New("not implemented")
}
