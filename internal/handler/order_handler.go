package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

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

	err := service.OrderServiceInstance.CreateOrder(&order)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create order: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

// GetAllOrdersHandler handles GET /orders
func GetAllOrdersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	orders, err := service.OrderServiceInstance.GetAllOrders()
	if err != nil {
		http.Error(w, "Failed to get orders", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(orders)
}

// GetOrderByIDHandler handles GET /orders/{id}
func GetOrderByIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 || pathParts[2] == "" {
		http.Error(w, "Order ID is required", http.StatusBadRequest)
		return
	}
	orderID := pathParts[2]

	order, err := service.OrderServiceInstance.GetOrderByID(orderID)
	if err != nil {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(order)
}

// UpdateOrderHandler handles PUT /orders/{id}
func UpdateOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 || pathParts[2] == "" {
		http.Error(w, "Order ID is required", http.StatusBadRequest)
		return
	}
	orderID := pathParts[2]

	// Распаковка JSON тела запроса
	var updatedOrder models.Order
	if err := json.NewDecoder(r.Body).Decode(&updatedOrder); err != nil {
		http.Error(w, "Invalid JSON input", http.StatusBadRequest)
		return
	}

	// Передача в бизнес-логику
	err := service.OrderServiceInstance.UpdateOrder(orderID, &updatedOrder)
	if err != nil {
		http.Error(w, "Failed to update order: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Order %s updated successfully", orderID)
}

// DeleteOrderHandler handles DELETE /orders/{id}
func DeleteOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 || pathParts[2] == "" {
		http.Error(w, "Order ID is required", http.StatusBadRequest)
		return
	}
	orderID := pathParts[2]

	err := service.OrderServiceInstance.DeleteOrder(orderID)
	if err != nil {
		http.Error(w, "Failed to delete order: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Order %s deleted successfully", orderID)
}

// CloseOrderHandler handles POST /orders/{id}/close
func CloseOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получение order ID из URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 || pathParts[3] != "close" {
		http.Error(w, "Invalid close order path", http.StatusBadRequest)
		return
	}

	orderID := pathParts[2]

	err := service.OrderServiceInstance.CloseOrder(orderID)
	if err != nil {
		http.Error(w, "Failed to close order: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Order %s closed successfully", orderID)
}
