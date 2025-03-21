package utils

import (
	"errors"
	"strings"
)

// извлекает order ID из URL вида /orders/{id} или /orders/{id}/close
func GetOrderIDFromPath(path string) (string, error) {
	pathParts := strings.Split(strings.Trim(path, "/"), "/")
	if len(pathParts) < 2 || pathParts[0] != "orders" {
		return "", errors.New("invalid order path")
	}
	return pathParts[1], nil
}

// проверяет, является ли путь /orders/{id}/close
func IsCloseOrderPath(path string) bool {
	pathParts := strings.Split(strings.Trim(path, "/"), "/")
	return len(pathParts) == 3 && pathParts[0] == "orders" && pathParts[2] == "close"
}
