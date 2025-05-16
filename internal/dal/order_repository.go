package dal

import (
	"database/sql"
	"frappuccino/models"
	"time"
)

type OrderRepoPostgres struct {
	db *sql.DB
}

func NewOrderRepo(db *sql.DB) *OrderRepoPostgres {
	return &OrderRepoPostgres{db: db}
}

func (r *OrderRepoPostgres) CreateOrder(customerName, status, createdAt string, items []models.OrderItem) (models.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.Order{}, err
	}
	defer tx.Rollback()

	orderID := "order_" + time.Now().Format("20060102150405")

	_, err = tx.Exec(`INSERT INTO orders (order_id, customer_name, status, created_at) VALUES ($1, $2, $3, $4)`,
		orderID, customerName, status, createdAt)
	if err != nil {
		return models.Order{}, err
	}

	for _, item := range items {
		_, err := tx.Exec(`INSERT INTO order_items (order_id, product_id, quantity) VALUES ($1, $2, $3)`,
			orderID, item.ProductID, item.Quantity)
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
		CreatedAt:    createdAt,
		Items:        items,
	}, nil
}

func (r *OrderRepoPostgres) LoadOrders() ([]models.Order, error) {
	rows, err := r.db.Query(`SELECT order_id, customer_name, status, created_at FROM orders`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.CustomerName, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}

		itemRows, err := r.db.Query(`SELECT product_id, quantity FROM order_items WHERE order_id = $1`, o.ID)
		if err != nil {
			return nil, err
		}

		for itemRows.Next() {
			var item models.OrderItem
			if err := itemRows.Scan(&item.ProductID, &item.Quantity); err != nil {
				return nil, err
			}
			o.Items = append(o.Items, item)
		}
		itemRows.Close()

		orders = append(orders, o)
	}
	return orders, nil
}

func (r *OrderRepoPostgres) GetOrderByID(orderID string) (models.Order, error) {
	var o models.Order
	err := r.db.QueryRow(`SELECT order_id, customer_name, status, created_at FROM orders WHERE order_id = $1`, orderID).
		Scan(&o.ID, &o.CustomerName, &o.Status, &o.CreatedAt)
	if err != nil {
		return models.Order{}, err
	}

	rows, err := r.db.Query(`SELECT product_id, quantity FROM order_items WHERE order_id = $1`, orderID)
	if err != nil {
		return models.Order{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.OrderItem
		if err := rows.Scan(&item.ProductID, &item.Quantity); err != nil {
			return models.Order{}, err
		}
		o.Items = append(o.Items, item)
	}

	return o, nil
}

func (r *OrderRepoPostgres) UpdateOrder(orderID string, updated models.Order) (models.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.Order{}, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`UPDATE orders SET customer_name = $1, status = $2, created_at = $3 WHERE order_id = $4`,
		updated.CustomerName, updated.Status, updated.CreatedAt, orderID)
	if err != nil {
		return models.Order{}, err
	}

	_, err = tx.Exec(`DELETE FROM order_items WHERE order_id = $1`, orderID)
	if err != nil {
		return models.Order{}, err
	}

	for _, item := range updated.Items {
		_, err := tx.Exec(`INSERT INTO order_items (order_id, product_id, quantity) VALUES ($1, $2, $3)`,
			orderID, item.ProductID, item.Quantity)
		if err != nil {
			return models.Order{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return models.Order{}, err
	}

	updated.ID = orderID
	return updated, nil
}

func (r *OrderRepoPostgres) DeleteOrder(orderID string) error {
	_, err := r.db.Exec(`DELETE FROM orders WHERE order_id = $1`, orderID)
	return err
}

func (r *OrderRepoPostgres) CloseOrder(orderID string) (models.Order, error) {
	_, err := r.db.Exec(`UPDATE orders SET status = 'closed' WHERE order_id = $1`, orderID)
	if err != nil {
		return models.Order{}, err
	}
	return r.GetOrderByID(orderID)
}
