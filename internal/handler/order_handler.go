package handler

import (
	"fmt"
	"net/http"
)

func HandleOrders(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "TODO: HandleOrders")
}

func HandleOrderByID(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "TODO: HandleOrderByID")
}
