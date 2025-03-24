package service

type ReportServiceInterface interface {
	GetTotalSales() (float64, error)
	GetPopularMenuItems() (map[string]int, error)
}
