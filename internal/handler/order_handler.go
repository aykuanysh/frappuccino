package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"git.platform.alem.school/amibragim/hot-coffee/models"
)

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

	fmt.Fprintf(w, "Order received: %+v\n", order)
}

func HandleOrderByID(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "TODO: HandleOrderByID")
}
