package models

import "time"

type InventoryItem struct {
	InventoryID int       `json:"inventory_id"`
	Name        string    `json:"name"`
	Quantity    int       `json:"quantity"`
	Unit        string    `json:"unit"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type MenuItemIngredient struct {
	IngredientID int     `json:"ingredient_id"`
	Quantity     float64 `json:"quantity"`
}

type MenuItem struct {
	ID          int                    `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Category    string                 `json:"category"`
	Tags        []string               `json:"tags"`
	Allergens   []string               `json:"allergens"`
	Price       float64                `json:"price"`
	Metadata    map[string]interface{} `json:"metadata"`
	Ingredients []MenuItemIngredient   `json:"ingredients"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

type OrderItem struct {
	ProductID     int                    `json:"product_id"`
	Quantity      int                    `json:"quantity"`
	PriceAtOrder  float64                `json:"price_at_order"`
	Customization map[string]interface{} `json:"customization,omitempty"`
}

type Order struct {
	ID           int         `json:"order_id"`
	CustomerName string      `json:"customer_name"`
	Status       string      `json:"status"`
	TotalAmount  float64     `json:"total_amount"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
	Items        []OrderItem `json:"items"`
}

type OrderStatusHistory struct {
	ID        int       `json:"id"`
	OrderID   int       `json:"order_id"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PriceHistory struct {
	ID         int       `json:"id"`
	MenuItemID int       `json:"menu_item_id"`
	OldPrice   float64   `json:"old_price"`
	NewPrice   float64   `json:"new_price"`
	ChangedAt  time.Time `json:"changed_at"`
}

type InventoryTransaction struct {
	ID              int       `json:"id"`
	InventoryID     int       `json:"inventory_id"`
	Quantity        int       `json:"quantity"`
	TransactionType string    `json:"transaction_type"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type SearchResultMenu struct {
	// Для результатов поиска по меню
	MenuID          int     `json:"menu_id"`
	MenuName        string  `json:"menu_name"`
	MenuDescription string  `json:"menu_description"`
	MenuPrice       float64 `json:"menu_price"`
}

type SearchResultOrder struct {
	// Для результатов поиска по заказам
	OrderID           int      `json:"order_id"`
	OrderCustomerName string   `json:"order_customer_name"`
	OrderItems        []string `json:"order_items"`
	OrderTotal        float64  `json:"order_total"`
	RelevanceOrder    float64  `json:"relevance_order"`
}

type SearchResults struct {
	MenuItems    []SearchResultMenu  `json:"menu_items"`
	Orders       []SearchResultOrder `json:"orders"`
	TotalMatches int                 `json:"total_matches"`
}
