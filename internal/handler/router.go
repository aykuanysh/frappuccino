package handler

import (
	"net/http"
	"strings"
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

	mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimSuffix(r.URL.Path, "/")

		if strings.HasSuffix(path, "/close") && r.Method == http.MethodPost {
			CloseOrderHandler(w, r)
			return
		}

		switch r.Method {
		case http.MethodGet:
			GetOrderByIDHandler(w, r)
		case http.MethodPut:
			UpdateOrderHandler(w, r)
		case http.MethodDelete:
			DeleteOrderHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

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
