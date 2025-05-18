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

func (h *MenuHandler) CreateMenuItem(w http.ResponseWriter, r *http.Request) {
	var newMenuItem models.MenuItem
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&newMenuItem); err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	newMenuItem, err := h.service.CreateMenuItem(
		newMenuItem.Name,
		newMenuItem.Description,
		newMenuItem.Category,
		newMenuItem.Tags,
		newMenuItem.Allergens,
		newMenuItem.Price,
		newMenuItem.Metadata,
		newMenuItem.Ingredients,
	)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusCreated, newMenuItem)
}

func (h *MenuHandler) GetAllMenuItems(w http.ResponseWriter, r *http.Request) {
	menuItems, err := h.service.GetAllMenuItems()
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusOK, menuItems)
}

func (h *MenuHandler) GetMenuItemByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid menu item ID"})
		return
	}

	menuItem, err := h.service.GetMenuItem(id)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusOK, menuItem)
}

func (h *MenuHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid menu item ID"})
		return
	}

	var updatedMenuItem models.MenuItem
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&updatedMenuItem); err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	updatedMenuItem, err = h.service.UpdateMenuItem(id, updatedMenuItem)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusOK, updatedMenuItem)
}

func (h *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Invalid menu item ID"})
		return
	}

	err = h.service.DeleteMenuItem(id)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusNoContent, nil)
}
