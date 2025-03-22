package handler

import (
	"fmt"
	"net/http"

	"git.platform.alem.school/amibragim/hot-coffee/internal/service"
)

type MenuHandler struct {
	service *service.MenuService
}

func NewMenuHandler(service *service.MenuService) *MenuHandler {
	return &MenuHandler{service: service}
}

func (handler *MenuHandler) CreateMenuItem(w http.ResponseWriter, r *http.Request) {}

func (handler *MenuHandler) GetAllMenuItems(w http.ResponseWriter, r *http.Request) {}

func (handler *MenuHandler) GetMenuItemByID(w http.ResponseWriter, r *http.Request) {}

func (handler *MenuHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {}

func (handler *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {}

func HandleMenu(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "TODO: HandleOrders")
}

func HandleMenuItemByID(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "TODO: HandleOrderByID")
}
