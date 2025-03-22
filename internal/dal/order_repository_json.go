package dal

import (
	"errors"
	"path/filepath"

	"git.platform.alem.school/amibragim/hot-coffee/models"
)

type OrderRepo struct {
	jsonPath string
}

func NewOrderRepo(dataDir string) *OrderRepo {
	return &OrderRepo{jsonPath: filepath.Join(dataDir, "inventory.json")}
}

func (repo *OrderRepo) CreateOrder(customerName, status, createdAt string, items []models.OrderItem) (models.Order, error) {
	return models.Order{}, errors.New("not implemented")
}

func (repo *OrderRepo) LoadOrders() ([]models.Order, error) {
	return nil, errors.New("not implemented")
}

func (repo *OrderRepo) GetOrderByID(orderID string) (models.Order, error) {
	return models.Order{}, errors.New("not implemented")
}

func (repo *OrderRepo) UpdateOrder(orderID string, updatedOrder models.Order) (models.Order, error) {
	return models.Order{}, errors.New("not implemented")
}

func (repo *OrderRepo) DeleteOrder(orderID string) error {
	return errors.New("not implemented")
}

func (repo *OrderRepo) CloseOrder(orderID string) (models.Order, error) {
	return models.Order{}, errors.New("not implemented")
}

func (repo *OrderRepo) SaveOrders(orders []models.Order) error {
	return errors.New("not implemented")
}
