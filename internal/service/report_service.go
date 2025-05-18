package service

import (
	"fmt"
	"frappuccino/internal/dal"
	"frappuccino/models"
	"log"
	"log/slog"
	"strings"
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

func (s *ReportService) Search(q string, filter string, minPrice, maxPrice float64) (models.SearchResults, error) {
	// Строка поиска, разбиваем на несколько слов для полнотекстового поиска
	queries := strings.Fields(q)
	searchQuery := "%" + strings.Join(queries, "%") + "%"

	// Если фильтр пустой или "all", ищем по всем данным (заказы и меню)

	log.Printf("Received Search request with parameters: q=%s, filter=%s, minPrice=%v, maxPrice=%v", q, filter, minPrice, maxPrice)

	// Переменные для хранения результатов поиска
	var ordersResults []models.SearchResultOrder
	var menuItemsResults []models.SearchResultMenu

	// Поиск в заказах и меню через репозитории
	if filter == "orders" {
		var err error
		log.Printf("Received Search request with parameters: q=%s, filter=%s, minPrice=%v, maxPrice=%v", q, filter, minPrice, maxPrice)

		ordersResults, err = s.orderRepo.Search(searchQuery, filter, minPrice, maxPrice)
		if err != nil {
			log.Printf("Servise during search: %v", err)

			return models.SearchResults{}, err
		}
	}

	if filter == "menu" {
		var err error
		log.Printf("Received SUKA request with parameters: q=%s, filter=%s, minPrice=%v, maxPrice=%v", q, filter, minPrice, maxPrice)

		menuItemsResults, err = s.menuRepo.Search(searchQuery, filter, minPrice, maxPrice)
		if err != nil {
			log.Printf("SERVIce during search: %v", err)

			return models.SearchResults{}, err
		}
	}

	// Формируем результат
	result := models.SearchResults{
		Orders:       ordersResults,
		MenuItems:    menuItemsResults,
		TotalMatches: len(ordersResults) + len(menuItemsResults),
	}

	return result, nil
}
