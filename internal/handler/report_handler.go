package handler

import (
	"frappuccino/internal/service"
	"log"
	"net/http"
	"strconv"
)

type reportHandler struct {
	service service.ReportServiceInterface
}

func newReportHandler(service *service.ReportService) *reportHandler {
	return &reportHandler{service: service}
}

func (handler *reportHandler) getTotalSales(w http.ResponseWriter, r *http.Request) {
	totalSales, err := handler.service.GetTotalSales()
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve total sales"})
		return
	}

	jsonResponse(w, http.StatusOK, map[string]float64{"total_sales": totalSales})
}

func (handler *reportHandler) getPopularMenuItems(w http.ResponseWriter, r *http.Request) {
	popularItems, err := handler.service.GetPopularMenuItems()
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve popular menu items"})
		return
	}

	jsonResponse(w, http.StatusOK, popularItems)
}

func (handler *reportHandler) getNumberOfOrderedItems(w http.ResponseWriter, r *http.Request) {
	startDate := r.URL.Query().Get("startDate")

	endDate := r.URL.Query().Get("endDate")

	result, err := handler.service.GetNumberOfOrderedItems(startDate, endDate)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	jsonResponse(w, http.StatusOK, result)
}

func (h *reportHandler) Search(w http.ResponseWriter, r *http.Request) {
	// Получаем параметры из URL-запроса
	q := r.URL.Query().Get("q")
	filter := r.URL.Query().Get("filter")
	minPriceStr := r.URL.Query().Get("minPrice")
	maxPriceStr := r.URL.Query().Get("maxPrice")

	// Логируем полученные параметры
	log.Printf("Received Search request with parameters: q=%s, filter=%s, minPrice=%s, maxPrice=%s", q, filter, minPriceStr, maxPriceStr)

	// Если строка поиска пуста, возвращаем ошибку
	if q == "" {
		log.Println("Error: Search query is required")
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Search query is required"})
		return
	}

	// Парсим параметры minPrice и maxPrice с проверкой на ошибки
	minPrice, err := strconv.ParseFloat(minPriceStr, 64)
	if err != nil {
		log.Printf("Error parsing minPrice: %v, defaulting to 0", err)
		minPrice = 0 // Если ошибка парсинга, ставим дефолтное значение
	}

	maxPrice, err := strconv.ParseFloat(maxPriceStr, 64)
	if err != nil {
		log.Printf("Error parsing maxPrice: %v, defaulting to 10000", err)
		maxPrice = 10000 // Если ошибка парсинга, ставим дефолтное значение
	}

	// Если параметры не переданы, задаем значения по умолчанию
	if minPrice == 0 {
		log.Println("Using default minPrice: 0")
	}
	if maxPrice == 0 {
		log.Println("Using default maxPrice: 10000")
	}

	// Выполняем поиск в репозитории
	log.Printf("Received Search request with parameters: q=%s, filter=%s, minPrice=%s, maxPrice=%s", q, filter, minPriceStr, maxPriceStr)

	results, err := h.service.Search(q, filter, minPrice, maxPrice)
	if err != nil {
		log.Printf("Error during search: %v", err)
		jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	log.Printf("CHeza %v", results)

	// Логируем количество результатов
	log.Printf("Search results: %d menu_items, %d orders", len(results.MenuItems), len(results.Orders))

	// Формируем и отправляем результат в формате JSON
	jsonResponse(w, http.StatusOK, map[string]interface{}{
		"menu_items":    results.MenuItems,
		"orders":        results.Orders,
		"total_matches": len(results.MenuItems) + len(results.Orders),
	})
}
