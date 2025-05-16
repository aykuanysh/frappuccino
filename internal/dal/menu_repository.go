package dal

import (
	"database/sql"
	"frappuccino/models"
)

type MenuRepoPostgres struct {
	db *sql.DB
}

func NewMenuRepo(db *sql.DB) *MenuRepoPostgres {
	return &MenuRepoPostgres{db: db}
}

func (r *MenuRepoPostgres) CreateMenuItem(itemID, name, description string, price float64, ingredients []models.MenuItemIngredient) (models.MenuItem, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.MenuItem{}, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`INSERT INTO menu_items (product_id, name, description, price) VALUES ($1, $2, $3, $4)`, itemID, name, description, price)
	if err != nil {
		return models.MenuItem{}, err
	}

	for _, ing := range ingredients {
		_, err := tx.Exec(`INSERT INTO menu_item_ingredients (product_id, ingredient_id, quantity) VALUES ($1, $2, $3)`, itemID, ing.IngredientID, ing.Quantity)
		if err != nil {
			return models.MenuItem{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return models.MenuItem{}, err
	}

	return models.MenuItem{
		ID:          itemID,
		Name:        name,
		Description: description,
		Price:       price,
		Ingredients: ingredients,
	}, nil
}

func (r *MenuRepoPostgres) LoadMenuItems() ([]models.MenuItem, error) {
	rows, err := r.db.Query(`SELECT product_id, name, description, price FROM menu_items`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.MenuItem
	for rows.Next() {
		var item models.MenuItem
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price); err != nil {
			return nil, err
		}

		// загружаем ингредиенты
		ingRows, err := r.db.Query(`SELECT ingredient_id, quantity FROM menu_item_ingredients WHERE product_id = $1`, item.ID)
		if err != nil {
			return nil, err
		}
		for ingRows.Next() {
			var ing models.MenuItemIngredient
			if err := ingRows.Scan(&ing.IngredientID, &ing.Quantity); err != nil {
				return nil, err
			}
			item.Ingredients = append(item.Ingredients, ing)
		}
		ingRows.Close()

		items = append(items, item)
	}

	return items, nil
}

func (r *MenuRepoPostgres) GetMenuItemByID(id string) (models.MenuItem, error) {
	var item models.MenuItem
	err := r.db.QueryRow(`SELECT product_id, name, description, price FROM menu_items WHERE product_id = $1`, id).
		Scan(&item.ID, &item.Name, &item.Description, &item.Price)
	if err != nil {
		return models.MenuItem{}, err
	}

	rows, err := r.db.Query(`SELECT ingredient_id, quantity FROM menu_item_ingredients WHERE product_id = $1`, id)
	if err != nil {
		return models.MenuItem{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var ing models.MenuItemIngredient
		if err := rows.Scan(&ing.IngredientID, &ing.Quantity); err != nil {
			return models.MenuItem{}, err
		}
		item.Ingredients = append(item.Ingredients, ing)
	}

	return item, nil
}

func (r *MenuRepoPostgres) UpdateMenuItem(id string, updated models.MenuItem) (models.MenuItem, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.MenuItem{}, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`UPDATE menu_items SET name = $1, description = $2, price = $3 WHERE product_id = $4`, updated.Name, updated.Description, updated.Price, id)
	if err != nil {
		return models.MenuItem{}, err
	}

	_, err = tx.Exec(`DELETE FROM menu_item_ingredients WHERE product_id = $1`, id)
	if err != nil {
		return models.MenuItem{}, err
	}

	for _, ing := range updated.Ingredients {
		_, err := tx.Exec(`INSERT INTO menu_item_ingredients (product_id, ingredient_id, quantity) VALUES ($1, $2, $3)`, id, ing.IngredientID, ing.Quantity)
		if err != nil {
			return models.MenuItem{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return models.MenuItem{}, err
	}

	return updated, nil
}

func (r *MenuRepoPostgres) DeleteMenuItem(id string) error {
	_, err := r.db.Exec(`DELETE FROM menu_items WHERE product_id = $1`, id)
	return err
}
