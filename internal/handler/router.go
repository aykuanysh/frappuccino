package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"git.platform.alem.school/amibragim/hot-coffee/internal/dal"
	"git.platform.alem.school/amibragim/hot-coffee/internal/service"
)

// RegisterRoutes регистрирует все маршруты API
func RegisterRoutes(mux *http.ServeMux, dir string) {
	orderRepo := dal.NewOrderRepo(dir)
	menuRepo := dal.NewMenuRepo(dir)
	inventoryRepo := dal.NewInventoryRepo(dir)

	orderService := service.NewOrderService(orderRepo, menuRepo, inventoryRepo)
	orderHandler := NewOrderHandler(orderService)

	menuService := service.NewMenuService(menuRepo, inventoryRepo)
	menuHandler := NewMenuHandler(menuService)

	inventoryService := service.NewInventoryService(dir)
	inventoryHandler := NewInventoryHandler(inventoryService)

	reportService := service.NewReportService(orderRepo, menuRepo)
	reportHandler := NewReportHandler(reportService)

	mux.HandleFunc("POST /orders", orderHandler.CreateOrder)
	mux.HandleFunc("GET /orders", orderHandler.GetAllOrders)
	mux.HandleFunc("GET /orders/{id}", orderHandler.GetOrderByID)
	mux.HandleFunc("PUT /orders/{id}", orderHandler.UpdateOrder)
	mux.HandleFunc("DELETE /orders/{id}", orderHandler.DeleteOrder)
	mux.HandleFunc("POST /orders/{id}/close", orderHandler.CloseOrder)

	mux.HandleFunc("POST /menu", menuHandler.CreateMenuItem)
	mux.HandleFunc("GET /menu", menuHandler.GetAllMenuItems)
	mux.HandleFunc("GET /menu/{id}", menuHandler.GetMenuItemByID)
	mux.HandleFunc("PUT /menu/{id}", menuHandler.UpdateMenuItem)
	mux.HandleFunc("DELETE /menu/{id}", menuHandler.DeleteMenuItem)

	mux.HandleFunc("POST /inventory", inventoryHandler.CreateInventoryItem)
	mux.HandleFunc("GET /inventory", inventoryHandler.GetAllInventoryItems)
	mux.HandleFunc("GET /inventory/{id}", inventoryHandler.GetInventoryItemByID)
	mux.HandleFunc("PUT /inventory/{id}", inventoryHandler.UpdateInventoryItem)
	mux.HandleFunc("DELETE /inventory/{id}", inventoryHandler.DeleteInventoryItem)

	mux.HandleFunc("GET /reports/total-sales", reportHandler.GetTotalSales)
	mux.HandleFunc("GET /reports/popular-items", reportHandler.GetPopularMenuItems)
}

func jsonResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			slog.Error("Failed to encode response", "error", err)
		}
	}
}
