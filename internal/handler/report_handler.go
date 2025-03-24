package handler

import (
	"net/http"

	"git.platform.alem.school/amibragim/hot-coffee/internal/service"
)

type reportHandler struct {
	service service.ReportServiceInterface
}

func newReportHandler(service *service.ReportService) *reportHandler {
	return &reportHandler{service: service}
}

func (handler *reportHandler) getTotalSales(w http.ResponseWriter, r *http.Request) {
	totalSales, err := handler.service.GetTotalSales()
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve total sales"})
		return
	}

	jsonResponse(w, http.StatusOK, map[string]float64{"total_sales": totalSales})
}

func (handler *reportHandler) getPopularMenuItems(w http.ResponseWriter, r *http.Request) {
	popularItems, err := handler.service.GetPopularMenuItems()
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve popular menu items"})
		return
	}

	jsonResponse(w, http.StatusOK, popularItems)
}
