package handler

import (
	"database/sql"
	"encoding/json"
	"frappuccino/internal/dal"
	"frappuccino/internal/service"
	"log/slog"
	"net/http"
)

// RegisterRoutes регистрирует все маршруты API
func RegisterRoutes(mux *http.ServeMux, db *sql.DB) {
	orderRepo := dal.NewOrderRepo(db)
	menuRepo := dal.NewMenuRepo(db)
	inventoryRepo := dal.NewInventoryRepo(db)

	orderService := service.NewOrderService(orderRepo, menuRepo, inventoryRepo)
	orderHandler := newOrderHandler(orderService)

	menuService := service.NewMenuService(menuRepo, inventoryRepo)
	menuHandler := newMenuHandler(menuService)

	inventoryService := service.NewInventoryService(db)
	inventoryHandler := newInventoryHandler(inventoryService)

	reportService := service.NewReportService(orderRepo, menuRepo)
	reportHandler := newReportHandler(reportService)

	mux.HandleFunc("POST /orders", orderHandler.CreateOrder)
	mux.HandleFunc("GET /orders", orderHandler.GetAllOrders)
	mux.HandleFunc("GET /orders/{id}", orderHandler.GetOrderByID)
	mux.HandleFunc("PUT /orders/{id}", orderHandler.UpdateOrder)
	mux.HandleFunc("DELETE /orders/{id}", orderHandler.DeleteOrder)
	mux.HandleFunc("POST /orders/{id}/close", orderHandler.CloseOrder)
	mux.HandleFunc("GET /orders/numberOfOrderedItems", reportHandler.getNumberOfOrderedItems)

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

	mux.HandleFunc("GET /reports/total-sales", reportHandler.getTotalSales)
	mux.HandleFunc("GET /reports/popular-items", reportHandler.getPopularMenuItems)

	mux.HandleFunc("GET /reports/search", reportHandler.Search)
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
