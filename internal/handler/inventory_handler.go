package handler

import (
	"encoding/json"
	"frappuccino/internal/service"
	"frappuccino/models"
	"net/http"
	"strconv"
)

type InventoryHandler struct {
	service service.InventoryServiceInterface
}

func newInventoryHandler(service service.InventoryServiceInterface) *InventoryHandler {
	return &InventoryHandler{service: service}
}

func (handler *InventoryHandler) CreateInventoryItem(w http.ResponseWriter, r *http.Request) {
	var newInventoryItem models.InventoryItem
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&newInventoryItem); err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	createdItem, err := handler.service.CreateInventoryItem(newInventoryItem)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusCreated, createdItem)
}

func (handler *InventoryHandler) GetAllInventoryItems(w http.ResponseWriter, r *http.Request) {
	inventoryItems, err := handler.service.GetAllInventoryItems()
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusOK, inventoryItems)
}

func (handler *InventoryHandler) GetInventoryItemByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid inventory ID"})
		return
	}

	inventoryItem, err := handler.service.GetInventoryItem(id)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusOK, inventoryItem)
}

func (handler *InventoryHandler) UpdateInventoryItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid inventory ID"})
		return
	}

	var updatedItem models.InventoryItem
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&updatedItem); err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	updatedItem, err = handler.service.UpdateInventoryItem(id, updatedItem)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusOK, updatedItem)
}

func (handler *InventoryHandler) DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid inventory ID"})
		return
	}

	err = handler.service.DeleteInventoryItem(id)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusNoContent, nil)
}
