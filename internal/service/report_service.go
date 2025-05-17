package service

import (
	"fmt"
	"frappuccino/internal/dal"
	"log/slog"
)

type ReportService struct {
	orderRepo dal.OrderRepository
	menuRepo  dal.MenuRepository
}

func NewReportService(orderRepo dal.OrderRepository, menuRepo dal.MenuRepository) *ReportService {
	return &ReportService{orderRepo: orderRepo, menuRepo: menuRepo}
}

func (service *ReportService) GetTotalSales() (float64, error) {
	orders, err := service.orderRepo.LoadOrders()
	if err != nil {
		slog.Error("Failed to load orders", "error", err)
		return 0, fmt.Errorf("failed to load orders: %v", err)
	}

	totalSales := 0.0
	for _, order := range orders {
		for _, item := range order.Items {
			menuItem, err := service.menuRepo.GetMenuItemByID(item.ProductID)
			if err != nil {
				slog.Warn("Menu item not found for order", "product_id", item.ProductID)
				continue
			}
			totalSales += float64(item.Quantity) * menuItem.Price
		}
	}

	return totalSales, nil
}

func (service *ReportService) GetPopularMenuItems() (map[string]int, error) {
	orders, err := service.orderRepo.LoadOrders()
	if err != nil {
		slog.Error("Failed to load orders", "error", err)
		return nil, fmt.Errorf("failed to load orders: %v", err)
	}

	popularItems := make(map[string]int)
	for _, order := range orders {
		for _, item := range order.Items {
			menuItem, err := service.menuRepo.GetMenuItemByID(item.ProductID)
			if err != nil {
				slog.Warn("Menu item not found for order item", "product_id", item.ProductID)
				continue
			}
			popularItems[menuItem.Name] += item.Quantity
		}
	}

	return popularItems, nil
}

func (s *ReportService) GetNumberOfOrderedItems(startDate, endDate string) (map[string]int, error) {
	return s.orderRepo.GetOrderedItemCounts(startDate, endDate)
}
