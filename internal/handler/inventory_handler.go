package handler

import (
	"fmt"
	"net/http"

	"git.platform.alem.school/amibragim/hot-coffee/internal/service"
)

type InventoryHandler struct {
	service *service.InventoryService
}

func NewInventoryHandler(service *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{service: service}
}

func (handler *InventoryHandler) CreateInventoryItem(w http.ResponseWriter, r *http.Request) {}

func (handler *InventoryHandler) GetAllInventoryItems(w http.ResponseWriter, r *http.Request) {}

func (handler *InventoryHandler) GetInventoryItemByID(w http.ResponseWriter, r *http.Request) {
}

func (handler *InventoryHandler) UpdateInventoryItem(w http.ResponseWriter, r *http.Request) {
}

func (handler *InventoryHandler) DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {
}

func HandleInventory(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "TODO: HandleOrders")
}

func HandleInventoryItemByID(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "TODO: HandleOrderByID")
}
