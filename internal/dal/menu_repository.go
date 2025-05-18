package dal

import (
	"database/sql"
	"encoding/json"
	"frappuccino/models"
	"strings"

	"github.com/lib/pq"
)

type MenuRepoPostgres struct {
	db *sql.DB
}

func NewMenuRepo(db *sql.DB) *MenuRepoPostgres {
	return &MenuRepoPostgres{db: db}
}

func (r *MenuRepoPostgres) DB() *sql.DB {
	return r.db
}

func (r *MenuRepoPostgres) CreateMenuItem(name, description, category string, tags, allergens []string, price float64, metadata map[string]interface{}, ingredients []models.MenuItemIngredient) (models.MenuItem, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.MenuItem{}, err
	}
	defer tx.Rollback()

	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return models.MenuItem{}, err
	}

	var id int
	err = tx.QueryRow(`
		INSERT INTO menu_items (name, description, category, tags, allergens, price, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`,
		name, description, category, pq.StringArray(tags), pq.StringArray(allergens), price, metadataJSON).Scan(&id)
	if err != nil {
		return models.MenuItem{}, err
	}

	for _, ing := range ingredients {
		_, err := tx.Exec(`INSERT INTO menu_item_ingredients (menu_item_id, inventory_id, ingredient_amount) VALUES ($1, $2, $3)`,
			id, ing.IngredientID, ing.Quantity)
		if err != nil {
			return models.MenuItem{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return models.MenuItem{}, err
	}

	return models.MenuItem{
		ID:          id,
		Name:        name,
		Description: description,
		Category:    category,
		Tags:        tags,
		Allergens:   allergens,
		Price:       price,
		Metadata:    metadata,
		Ingredients: ingredients,
	}, nil
}

func (r *MenuRepoPostgres) LoadMenuItems() ([]models.MenuItem, error) {
	rows, err := r.db.Query(`SELECT id, name, description, category, tags, allergens, price, metadata FROM menu_items`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.MenuItem
	for rows.Next() {
		var item models.MenuItem
		var tags, allergens []string
		var metadataBytes []byte

		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Category, pq.Array(&tags), pq.Array(&allergens), &item.Price, &metadataBytes); err != nil {
			return nil, err
		}

		item.Tags = tags
		item.Allergens = allergens

		if err := json.Unmarshal(metadataBytes, &item.Metadata); err != nil {
			return nil, err
		}

		// Load ingredients
		ingRows, err := r.db.Query(`SELECT inventory_id, ingredient_amount FROM menu_item_ingredients WHERE menu_item_id = $1`, item.ID)
		if err != nil {
			return nil, err
		}
		defer ingRows.Close()

		for ingRows.Next() {
			var ing models.MenuItemIngredient
			if err := ingRows.Scan(&ing.IngredientID, &ing.Quantity); err != nil {
				return nil, err
			}
			item.Ingredients = append(item.Ingredients, ing)
		}

		items = append(items, item)
	}

	return items, nil
}

func (r *MenuRepoPostgres) GetMenuItemByID(id int) (models.MenuItem, error) {
	var item models.MenuItem
	var tags, allergens []string
	var metadataBytes []byte

	err := r.db.QueryRow(`SELECT id, name, description, category, tags, allergens, price, metadata FROM menu_items WHERE id = $1`, id).
		Scan(&item.ID, &item.Name, &item.Description, &item.Category, pq.Array(&tags), pq.Array(&allergens), &item.Price, &metadataBytes)
	if err != nil {
		return models.MenuItem{}, err
	}

	item.Tags = tags
	item.Allergens = allergens
	if err := json.Unmarshal(metadataBytes, &item.Metadata); err != nil {
		return models.MenuItem{}, err
	}

	rows, err := r.db.Query(`SELECT inventory_id, ingredient_amount FROM menu_item_ingredients WHERE menu_item_id = $1`, id)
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

func (r *MenuRepoPostgres) UpdateMenuItem(id int, updated models.MenuItem) (models.MenuItem, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.MenuItem{}, err
	}
	defer tx.Rollback()

	metadataJSON, err := json.Marshal(updated.Metadata)
	if err != nil {
		return models.MenuItem{}, err
	}

	_, err = tx.Exec(`
		UPDATE menu_items SET name = $1, description = $2, category = $3, tags = $4, allergens = $5, price = $6, metadata = $7, updated_at = CURRENT_TIMESTAMP
		WHERE id = $8`,
		updated.Name, updated.Description, updated.Category, pq.StringArray(updated.Tags), pq.StringArray(updated.Allergens), updated.Price, metadataJSON, id)
	if err != nil {
		return models.MenuItem{}, err
	}

	_, err = tx.Exec(`DELETE FROM menu_item_ingredients WHERE menu_item_id = $1`, id)
	if err != nil {
		return models.MenuItem{}, err
	}

	for _, ing := range updated.Ingredients {
		_, err := tx.Exec(`INSERT INTO menu_item_ingredients (menu_item_id, inventory_id, ingredient_amount) VALUES ($1, $2, $3)`,
			id, ing.IngredientID, ing.Quantity)
		if err != nil {
			return models.MenuItem{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return models.MenuItem{}, err
	}

	updated.ID = id
	return updated, nil
}

func (r *MenuRepoPostgres) DeleteMenuItem(id int) error {
	_, err := r.db.Exec(`DELETE FROM menu_items WHERE id = $1`, id)
	return err
}

func (r *MenuRepoPostgres) Search(q, filter string, minPrice, maxPrice float64) ([]models.SearchResultMenu, error) {
	// Разделяем строку поиска на отдельные слова
	queries := strings.Fields(q)
	searchQuery := "%" + strings.Join(queries, "%") + "%"

	// Формируем базовый запрос для полнотекстового поиска
	var query string
	if filter == "menu" {
		// Поиск только по меню
		query = `
			SELECT 
				mi.id AS menu_id,
				mi.name AS menu_name,
				mi.description AS menu_description,
				mi.price AS menu_price
			FROM menu_items mi
			WHERE 
				mi.name LIKE $1
				OR mi.description LIKE $1
				AND mi.price BETWEEN $2 AND $3;
	`
	}

	// Выполнение запроса
	rows, err := r.db.Query(query, searchQuery, minPrice, maxPrice)
	if err != nil {
		return nil, err
	}

	var results []models.SearchResultMenu
	for rows.Next() {
		var result models.SearchResultMenu
		if err := rows.Scan(
			&result.MenuID, &result.MenuName, &result.MenuDescription, &result.MenuPrice,
		); err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, nil
}
