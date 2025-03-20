package handler

import (
	"fmt"
	"net/http"
)

func HandleInventory(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "TODO: HandleOrders")
}

func HandleInventoryItemByID(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "TODO: HandleOrderByID")
}
