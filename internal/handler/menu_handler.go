package handler

import (
	"fmt"
	"net/http"
)

func HandleMenu(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "TODO: HandleOrders")
}

func HandleMenuItemByID(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "TODO: HandleOrderByID")
}
