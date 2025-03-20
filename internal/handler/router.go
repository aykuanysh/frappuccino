package handler

import (
	"net/http"
)

// RegisterRoutes регистрирует все маршруты API
func RegisterRoutes(mux *http.ServeMux) {
	// Заказы
	mux.HandleFunc("/orders", HandleOrders)         // GET, POST
	mux.HandleFunc("/orders/{id}", HandleOrderByID) // GET, PUT, DELETE, POST /close

	// Меню
	mux.HandleFunc("/menu", HandleMenu)              // GET, POST
	mux.HandleFunc("/menu/{id}", HandleMenuItemByID) // GET, PUT, DELETE

	// Инвентарь
	mux.HandleFunc("/inventory", HandleInventory)              // GET, POST
	mux.HandleFunc("/inventory/{id}", HandleInventoryItemByID) // GET, PUT, DELETE

	// // Отчеты
	// mux.HandleFunc("/reports/total-sales", HandleTotalSales)
	// mux.HandleFunc("/reports/popular-items", HandlePopularItems)
}
