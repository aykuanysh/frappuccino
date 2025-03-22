package handler

import (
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

	mux.HandleFunc("GET /orders", orderHandler.GetAllOrders)
	mux.HandleFunc("POST /orders", orderHandler.CreateOrder)
	mux.HandleFunc("GET /orders/{id}", orderHandler.GetOrderByID)
	mux.HandleFunc("PUT /orders/{id}", orderHandler.UpdateOrder)
	mux.HandleFunc("DELETE /orders/{id}", orderHandler.DeleteOrder)
	mux.HandleFunc("POST /orders/{id}/close", orderHandler.CloseOrder)

	mux.HandleFunc("GET /menu", menuHandler.GetAllMenuItems)
	mux.HandleFunc("POST /menu", menuHandler.CreateMenuItem)
	mux.HandleFunc("GET /menu/{id}", menuHandler.GetMenuItemByID)
	mux.HandleFunc("PUT /menu/{id}", menuHandler.UpdateMenuItem)
	mux.HandleFunc("DELETE /menu/{id}", menuHandler.DeleteMenuItem)

	mux.HandleFunc("GET /inventory", inventoryHandler.GetAllInventoryItems)
	mux.HandleFunc("POST /inventory", inventoryHandler.CreateInventoryItem)
	mux.HandleFunc("GET /inventory/{id}", inventoryHandler.GetInventoryItemByID)
	mux.HandleFunc("PUT /inventory/{id}", inventoryHandler.UpdateInventoryItem)
	mux.HandleFunc("DELETE /inventory/{id}", inventoryHandler.DeleteInventoryItem)

	mux.HandleFunc("GET /reports/total-sales", reportHandler.GetTotalSales)
	mux.HandleFunc("GET /reports/popular-items", reportHandler.GetPopularMenuItems)

	//// Заказы
	//mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
	//	switch r.Method {
	//	case http.MethodPost:
	//		CreateOrderHandler(w, r)
	//	case http.MethodGet:
	//		GetAllOrdersHandler(w, r)
	//	default:
	//		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	//	}
	//})
	//
	//mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
	//	path := strings.TrimSuffix(r.URL.Path, "/")
	//
	//	if strings.HasSuffix(path, "/close") && r.Method == http.MethodPost {
	//		CloseOrderHandler(w, r)
	//		return
	//	}
	//
	//	switch r.Method {
	//	case http.MethodGet:
	//		GetOrderByIDHandler(w, r)
	//	case http.MethodPut:
	//		UpdateOrderHandler(w, r)
	//	case http.MethodDelete:
	//		DeleteOrderHandler(w, r)
	//	default:
	//		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	//	}
	//})
	//
	//// Меню
	//mux.HandleFunc("/menu", HandleMenu)          // GET, POST
	//mux.HandleFunc("/menu/", HandleMenuItemByID) // GET, PUT, DELETE
	//
	//// Инвентарь
	//mux.HandleFunc("/inventory", HandleInventory)          // GET, POST
	//mux.HandleFunc("/inventory/", HandleInventoryItemByID) // GET, PUT, DELETE

	// // Отчеты
	// mux.HandleFunc("/reports/total-sales", HandleTotalSales)
	// mux.HandleFunc("/reports/popular-items", HandlePopularItems)
}
