package handler

import (
	"net/http"

	"git.platform.alem.school/amibragim/hot-coffee/internal/service"
)

type OrderHandler struct {
	service *service.OrderService
}

func NewOrderHandler(service *service.OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {}

func (h *OrderHandler) GetAllOrders(w http.ResponseWriter, r *http.Request) {}

func (h *OrderHandler) GetOrderByID(w http.ResponseWriter, r *http.Request) {}

func (h *OrderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {}

func (h *OrderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {}

func (h *OrderHandler) CloseOrder(w http.ResponseWriter, r *http.Request) {}

//// CreateOrderHandler handles POST /orders
//func CreateOrderHandler(w http.ResponseWriter, r *http.Request) {
//	if r.Method != http.MethodPost {
//		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
//		return
//	}
//
//	var order models.Order
//	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
//		http.Error(w, "Invalid JSON input", http.StatusBadRequest)
//		return
//	}
//
//	err := service.OrderServiceInstance.CreateOrder(&order)
//	if err != nil {
//		http.Error(w, fmt.Sprintf("Failed to create order: %v", err), http.StatusInternalServerError)
//		return
//	}
//
//	w.WriteHeader(http.StatusCreated)
//
//	if err := json.NewEncoder(w).Encode(order); err != nil {
//		return
//	}
//}
//
//// GetAllOrdersHandler handles GET /orders
//func GetAllOrdersHandler(w http.ResponseWriter, r *http.Request) {
//	if r.Method != http.MethodGet {
//		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
//		return
//	}
//
//	orders, err := service.OrderServiceInstance.GetAllOrders()
//	if err != nil {
//		http.Error(w, "Failed to get orders", http.StatusInternalServerError)
//		return
//	}
//
//	w.WriteHeader(http.StatusOK)
//
//	if err := json.NewEncoder(w).Encode(orders); err != nil {
//		return
//	}
//}
//
//// GetOrderByIDHandler handles GET /orders/{id}
//func GetOrderByIDHandler(w http.ResponseWriter, r *http.Request) {
//	if r.Method != http.MethodGet {
//		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
//		return
//	}
//
//	orderID, err := utils.GetOrderIDFromPath(r.URL.Path)
//	if err != nil {
//		http.Error(w, "Invalid order ID in path", http.StatusBadRequest)
//		return
//	}
//
//	order, err := service.OrderServiceInstance.GetOrderByID(orderID)
//	if err != nil {
//		http.Error(w, "Order not found", http.StatusNotFound)
//		return
//	}
//
//	w.WriteHeader(http.StatusOK)
//
//	if err := json.NewEncoder(w).Encode(order); err != nil {
//		return
//	}
//}
//
//// UpdateOrderHandler handles PUT /orders/{id}
//func UpdateOrderHandler(w http.ResponseWriter, r *http.Request) {
//	if r.Method != http.MethodPut {
//		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
//		return
//	}
//
//	orderID, err := utils.GetOrderIDFromPath(r.URL.Path)
//	if err != nil {
//		http.Error(w, "Invalid order ID in path", http.StatusBadRequest)
//		return
//	}
//
//	var updatedOrder models.Order
//	if err := json.NewDecoder(r.Body).Decode(&updatedOrder); err != nil {
//		http.Error(w, "Invalid JSON input", http.StatusBadRequest)
//		return
//	}
//
//	err = service.OrderServiceInstance.UpdateOrder(orderID, &updatedOrder)
//	if err != nil {
//		http.Error(w, "Failed to update order: "+err.Error(), http.StatusInternalServerError)
//		return
//	}
//
//	w.WriteHeader(http.StatusOK)
//	fmt.Fprintf(w, "Order %s updated successfully", orderID)
//}
//
//// DeleteOrderHandler handles DELETE /orders/{id}
//func DeleteOrderHandler(w http.ResponseWriter, r *http.Request) {
//	if r.Method != http.MethodDelete {
//		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
//		return
//	}
//
//	orderID, err := utils.GetOrderIDFromPath(r.URL.Path)
//	if err != nil {
//		http.Error(w, "Invalid order ID in path", http.StatusBadRequest)
//		return
//	}
//
//	err = service.OrderServiceInstance.DeleteOrder(orderID)
//	if err != nil {
//		http.Error(w, "Failed to delete order: "+err.Error(), http.StatusInternalServerError)
//		return
//	}
//
//	w.WriteHeader(http.StatusOK)
//	fmt.Fprintf(w, "Order %s deleted successfully", orderID)
//}
//
//// CloseOrderHandler handles POST /orders/{id}/close
//func CloseOrderHandler(w http.ResponseWriter, r *http.Request) {
//	if r.Method != http.MethodPost {
//		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
//		return
//	}
//
//	if !utils.IsCloseOrderPath(r.URL.Path) {
//		http.Error(w, "Invalid close order path", http.StatusBadRequest)
//		return
//	}
//
//	orderID, err := utils.GetOrderIDFromPath(r.URL.Path)
//	if err != nil {
//		http.Error(w, "Invalid order ID in path", http.StatusBadRequest)
//		return
//	}
//
//	err = service.OrderServiceInstance.CloseOrder(orderID)
//	if err != nil {
//		http.Error(w, "Failed to close order: "+err.Error(), http.StatusInternalServerError)
//		return
//	}
//
//	w.WriteHeader(http.StatusOK)
//	fmt.Fprintf(w, "Order %s closed successfully", orderID)
//}
