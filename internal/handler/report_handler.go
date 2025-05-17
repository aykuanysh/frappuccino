package handler

import (
	"frappuccino/internal/service"
	"net/http"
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

func (handler *reportHandler) getNumberOfOrderedItems(w http.ResponseWriter, r *http.Request) {
	startDate := r.URL.Query().Get("startDate")
	endDate := r.URL.Query().Get("endDate")

	result, err := handler.service.GetNumberOfOrderedItems(startDate, endDate)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusOK, result)
}
