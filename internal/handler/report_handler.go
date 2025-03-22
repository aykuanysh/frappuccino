package handler

import (
	"git.platform.alem.school/amibragim/hot-coffee/internal/service"
	"net/http"
)

type ReportHandler struct {
	service *service.ReportService
}

func NewReportHandler(service *service.ReportService) *ReportHandler {
	return &ReportHandler{service: service}
}

func (h *ReportHandler) GetTotalSales(w http.ResponseWriter, r *http.Request) {}

func (h *ReportHandler) GetPopularMenuItems(w http.ResponseWriter, r *http.Request) {}
