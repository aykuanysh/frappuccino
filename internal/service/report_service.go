package service

import (
	"errors"

	"git.platform.alem.school/amibragim/hot-coffee/internal/dal"
)

type ReportService struct {
	orderRepo dal.OrderRepository
	menuRepo  dal.MenuRepository
}

func NewReportService(orderRepo dal.OrderRepository, menuRepo dal.MenuRepository) *ReportService {
	return &ReportService{orderRepo: orderRepo, menuRepo: menuRepo}
}

func (s *ReportService) GetTotalSales() (float64, error) {
	return 0, errors.New("not implemented")
}

func (s *ReportService) GetPopularMenuItems() (map[string]int, error) {
	return nil, errors.New("not implemented")
}
