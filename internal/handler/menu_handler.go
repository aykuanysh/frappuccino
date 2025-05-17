package handler

import (
	"encoding/json"
	"frappuccino/internal/service"
	"frappuccino/models"
	"net/http"
	"strconv"
)

type MenuHandler struct {
	service service.MenuServiceInterface
}

func newMenuHandler(service service.MenuServiceInterface) *MenuHandler {
	return &MenuHandler{service: service}
}

func (handler *MenuHandler) CreateMenuItem(w http.ResponseWriter, r *http.Request) {
	var newMenuItem models.MenuItem
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&newMenuItem); err != nil {
		jsonResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	newMenuItem, err := handler.service.CreateMenuItem(newMenuItem)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusOK, newMenuItem)
}

func (handler *MenuHandler) GetAllMenuItems(w http.ResponseWriter, r *http.Request) {
	menuItems, err := handler.service.GetAllMenuItems()
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonResponse(w, http.StatusOK, menuItems)
}

func (handler *MenuHandler) GetMenuItemByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid menu item ID"})
		return
	}

	menuItem, err := handler.service.GetMenuItem(id)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonResponse(w, http.StatusOK, menuItem)
}

func (handler *MenuHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid menu item ID"})
		return
	}

	var updatedMenuItem models.MenuItem
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&updatedMenuItem); err != nil {
		jsonResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	updatedMenuItem, err = handler.service.UpdateMenuItem(id, updatedMenuItem)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonResponse(w, http.StatusOK, updatedMenuItem)
}

func (handler *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid menu item ID"})
		return
	}

	err = handler.service.DeleteMenuItem(id)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonResponse(w, http.StatusNoContent, nil)
}
