package dal

import (
	"database/sql"
	"encoding/json"
	"frappuccino/models"
	"strings"
	"time"

	"github.com/lib/pq"
)

type OrderRepoPostgres struct {
	db *sql.DB
}

func NewOrderRepo(db *sql.DB) *OrderRepoPostgres {
	return &OrderRepoPostgres{db: db}
}

func (r *OrderRepoPostgres) CreateOrder(customerName, status string, createdAt time.Time, items []models.OrderItem) (models.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.Order{}, err
	}
	defer tx.Rollback()

	var totalAmount float64
	for _, item := range items {
		totalAmount += item.PriceAtOrder * float64(item.Quantity)
	}

	var orderID int
	var actualCreatedAt, updatedAt time.Time

	err = tx.QueryRow(`
		INSERT INTO orders (customer_name, status, total_amount, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING order_id, created_at, updated_at`,
		customerName, status, totalAmount, createdAt,
	).Scan(&orderID, &actualCreatedAt, &updatedAt)
	if err != nil {
		return models.Order{}, err
	}

	for _, item := range items {
		customJSON, err := json.Marshal(item.Customization)
		if err != nil {
			return models.Order{}, err
		}

		_, err = tx.Exec(`
			INSERT INTO order_items (order_id, menu_item_id, quantity, price_at_order, customization)
			VALUES ($1, $2, $3, $4, $5)`,
			orderID, item.ProductID, item.Quantity, item.PriceAtOrder, customJSON)
		if err != nil {
			return models.Order{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return models.Order{}, err
	}

	return models.Order{
		ID:           orderID,
		CustomerName: customerName,
		Status:       status,
		TotalAmount:  totalAmount,
		CreatedAt:    actualCreatedAt,
		UpdatedAt:    updatedAt,
		Items:        items,
	}, nil
}

func (r *OrderRepoPostgres) LoadOrders() ([]models.Order, error) {
	rows, err := r.db.Query(`SELECT order_id, customer_name, status, total_amount, created_at, updated_at FROM orders`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.CustomerName, &o.Status, &o.TotalAmount, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}

		itemRows, err := r.db.Query(`SELECT menu_item_id, quantity, price_at_order, customization FROM order_items WHERE order_id = $1`, o.ID)
		if err != nil {
			return nil, err
		}

		for itemRows.Next() {
			var item models.OrderItem
			var customizationJSON []byte
			if err := itemRows.Scan(&item.ProductID, &item.Quantity, &item.PriceAtOrder, &customizationJSON); err != nil {
				itemRows.Close()
				return nil, err
			}
			_ = json.Unmarshal(customizationJSON, &item.Customization)
			o.Items = append(o.Items, item)
		}
		itemRows.Close()

		orders = append(orders, o)
	}
	return orders, nil
}

func (r *OrderRepoPostgres) GetOrderByID(orderID int) (models.Order, error) {
	var o models.Order
	err := r.db.QueryRow(`
		SELECT order_id, customer_name, status, total_amount, created_at, updated_at
		FROM orders WHERE order_id = $1`, orderID).
		Scan(&o.ID, &o.CustomerName, &o.Status, &o.TotalAmount, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return models.Order{}, err
	}

	rows, err := r.db.Query(`
		SELECT menu_item_id, quantity, price_at_order, customization
		FROM order_items WHERE order_id = $1`, orderID)
	if err != nil {
		return models.Order{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.OrderItem
		var customizationJSON []byte
		if err := rows.Scan(&item.ProductID, &item.Quantity, &item.PriceAtOrder, &customizationJSON); err != nil {
			return models.Order{}, err
		}
		_ = json.Unmarshal(customizationJSON, &item.Customization)
		o.Items = append(o.Items, item)
	}

	return o, nil
}

func (r *OrderRepoPostgres) UpdateOrder(orderID int, updated models.Order) (models.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.Order{}, err
	}
	defer tx.Rollback()

	var totalAmount float64
	for _, item := range updated.Items {
		totalAmount += item.PriceAtOrder * float64(item.Quantity)
	}

	_, err = tx.Exec(`
		UPDATE orders
		SET customer_name = $1, status = $2, created_at = $3, total_amount = $4, updated_at = CURRENT_TIMESTAMP
		WHERE order_id = $5`,
		updated.CustomerName, updated.Status, updated.CreatedAt, totalAmount, orderID)
	if err != nil {
		return models.Order{}, err
	}

	_, err = tx.Exec(`DELETE FROM order_items WHERE order_id = $1`, orderID)
	if err != nil {
		return models.Order{}, err
	}

	for _, item := range updated.Items {
		customJSON, err := json.Marshal(item.Customization)
		if err != nil {
			return models.Order{}, err
		}

		_, err = tx.Exec(`
			INSERT INTO order_items (order_id, menu_item_id, quantity, price_at_order, customization)
			VALUES ($1, $2, $3, $4, $5)`,
			orderID, item.ProductID, item.Quantity, item.PriceAtOrder, customJSON)
		if err != nil {
			return models.Order{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return models.Order{}, err
	}

	updated.ID = orderID
	updated.TotalAmount = totalAmount
	updated.UpdatedAt = time.Now()
	return updated, nil
}

func (r *OrderRepoPostgres) DeleteOrder(orderID int) error {
	_, err := r.db.Exec(`DELETE FROM orders WHERE order_id = $1`, orderID)
	return err
}

func (r *OrderRepoPostgres) CloseOrder(orderID int) (models.Order, error) {
	_, err := r.db.Exec(`UPDATE orders SET status = 'CLOSED', updated_at = CURRENT_TIMESTAMP WHERE order_id = $1`, orderID)
	if err != nil {
		return models.Order{}, err
	}
	return r.GetOrderByID(orderID)
}

func (r *OrderRepoPostgres) GetOrderedItemCounts(startDate, endDate string) (map[string]int, error) {
	query := `
		SELECT mi.name, SUM(oi.quantity) AS total_quantity
		FROM order_items oi
		JOIN orders o ON oi.order_id = o.order_id
		JOIN menu_items mi ON oi.menu_item_id = mi.id
		WHERE ($1 = '' OR o.created_at::date >= $1::date)
		  AND ($2 = '' OR o.created_at::date <= $2::date)
		GROUP BY mi.name
		ORDER BY total_quantity DESC;
	`

	rows, err := r.db.Query(query, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var name string
		var quantity int
		if err := rows.Scan(&name, &quantity); err != nil {
			return nil, err
		}
		counts[name] = quantity
	}

	return counts, nil
}

func (r *OrderRepoPostgres) DB() *sql.DB {
	return r.db
}

func (r *OrderRepoPostgres) Search(q, filter string, minPrice, maxPrice float64) ([]models.SearchResultOrder, error) {
	// Разделяем строку поиска на отдельные слова
	queries := strings.Fields(q)
	searchQuery := "%" + strings.Join(queries, "%") + "%"

	// Формируем базовый запрос для полнотекстового поиска
	var query string
	if filter == "orders" {
		// Поиск только по заказам
		query = `
		SELECT 
			o.order_id AS order_id,
			o.customer_name AS order_customer_name,
			array_agg(mi.name) AS order_items,
			SUM(mi.price * oi.quantity) AS order_total,
			ts_rank_cd(to_tsvector(o.customer_name), query) AS relevance_order
		FROM orders o
		JOIN order_items oi ON o.order_id = oi.order_id
		JOIN menu_items mi ON oi.menu_item_id = mi.id,
		to_tsquery($1) AS query
		WHERE 
			o.customer_name ILIKE $2
		GROUP BY o.order_id
		HAVING SUM(mi.price * oi.quantity) BETWEEN $3 AND $4
		ORDER BY relevance_order DESC;
	`
	}

	// Выполнение запроса
	rows, err := r.db.Query(query, searchQuery, minPrice, maxPrice)
	if err != nil {
		return nil, err
	}

	var results []models.SearchResultOrder
	for rows.Next() {
		var result models.SearchResultOrder
		if err := rows.Scan(
			&result.OrderID, &result.OrderCustomerName, pq.Array(&result.OrderItems), &result.OrderTotal, &result.RelevanceOrder,
		); err != nil {
			return nil, err // Возвращаем ошибку, если не удаётся отсканировать
		}
		results = append(results, result)
	}
	return results, nil
}
