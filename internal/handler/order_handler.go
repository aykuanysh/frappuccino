package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"git.platform.alem.school/amibragim/hot-coffee/internal/service"
	"git.platform.alem.school/amibragim/hot-coffee/models"
)

// CreateOrderHandler handles POST /orders
func CreateOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var order models.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, "Invalid JSON input", http.StatusBadRequest)
		return
	}

	err := service.OrderServiceInstance.CreateOrder(&order) // ← временно, будет глобальный сервис
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create order: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

func HandleOrderByID(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "TODO: HandleOrderByID")
}
