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

func (h *reportHandler) getTotalSales(w http.ResponseWriter, r *http.Request) {}

func (h *reportHandler) getPopularMenuItems(w http.ResponseWriter, r *http.Request) {}
