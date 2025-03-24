package handler

import (
	"encoding/json"
	"net/http"

	"git.platform.alem.school/amibragim/hot-coffee/models"

	"git.platform.alem.school/amibragim/hot-coffee/internal/service"
)

type MenuHandler struct {
	service service.MenuServiceInterface
}

func newMenuHandler(service *service.MenuService) *MenuHandler {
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
	id := r.PathValue("id")
	menuItem, err := handler.service.GetMenuItem(id)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonResponse(w, http.StatusOK, menuItem)
}

func (handler *MenuHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {
	var updatedMenuItem models.MenuItem
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&updatedMenuItem); err != nil {
		jsonResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	id := r.PathValue("id")
	updatedMenuItem, err := handler.service.UpdateMenuItem(id, updatedMenuItem)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonResponse(w, http.StatusOK, updatedMenuItem)
}

func (handler *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := handler.service.DeleteMenuItem(id)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonResponse(w, http.StatusNoContent, nil)
}
