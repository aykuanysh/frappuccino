package models

type InventoryItem struct {
	InventoryID int    `json:"inventory_id"`
	Name        string `json:"name"`
	Quantity    int    `json:"quantity"`
	Unit        string `json:"unit"`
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
}

type Order struct {
	ID           int         `json:"order_id"`
	CustomerName string      `json:"customer_name"`
	Status       string      `json:"status"`
	CreatedAt    string      `json:"created_at"`
	Items        []OrderItem `json:"items"`
}

type OrderItem struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}
