package handler

import (
	"net/http"
)

// RegisterRoutes регистрирует все маршруты API
func RegisterRoutes(mux *http.ServeMux) {
	// Заказы
	mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			CreateOrderHandler(w, r)
		case http.MethodGet:
			GetAllOrdersHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/orders/", HandleOrderByID) // GET, PUT, DELETE, POST /close

	// Меню
	mux.HandleFunc("/menu", HandleMenu)          // GET, POST
	mux.HandleFunc("/menu/", HandleMenuItemByID) // GET, PUT, DELETE

	// Инвентарь
	mux.HandleFunc("/inventory", HandleInventory)          // GET, POST
	mux.HandleFunc("/inventory/", HandleInventoryItemByID) // GET, PUT, DELETE

	// // Отчеты
	// mux.HandleFunc("/reports/total-sales", HandleTotalSales)
	// mux.HandleFunc("/reports/popular-items", HandlePopularItems)
}
