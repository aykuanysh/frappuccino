package dal

import (
	"database/sql"
	"frappuccino/models"
)

type InventoryRepoPostgres struct {
	db *sql.DB
}

func NewInventoryRepo(db *sql.DB) *InventoryRepoPostgres {
	return &InventoryRepoPostgres{db: db}
}

func (r *InventoryRepoPostgres) CreateInventoryItem(id, name string, quantity float64, unit string) (models.InventoryItem, error) {
	_, err := r.db.Exec(`INSERT INTO inventory (ingredient_id, name, quantity, unit) VALUES ($1, $2, $3, $4)`, id, name, quantity, unit)
	if err != nil {
		return models.InventoryItem{}, err
	}
	return models.InventoryItem{IngredientID: id, Name: name, Quantity: quantity, Unit: unit}, nil
}

func (r *InventoryRepoPostgres) LoadInventory() ([]models.InventoryItem, error) {
	rows, err := r.db.Query(`SELECT ingredient_id, name, quantity, unit FROM inventory`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.InventoryItem
	for rows.Next() {
		var i models.InventoryItem
		if err := rows.Scan(&i.IngredientID, &i.Name, &i.Quantity, &i.Unit); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, nil
}

func (r *InventoryRepoPostgres) GetInventoryItemByID(id string) (models.InventoryItem, error) {
	var i models.InventoryItem
	err := r.db.QueryRow(`SELECT ingredient_id, name, quantity, unit FROM inventory WHERE ingredient_id = $1`, id).
		Scan(&i.IngredientID, &i.Name, &i.Quantity, &i.Unit)
	if err != nil {
		return models.InventoryItem{}, err
	}
	return i, nil
}

func (r *InventoryRepoPostgres) UpdateInventoryItem(id string, item models.InventoryItem) (models.InventoryItem, error) {
	_, err := r.db.Exec(`UPDATE inventory SET name = $1, quantity = $2, unit = $3 WHERE ingredient_id = $4`,
		item.Name, item.Quantity, item.Unit, id)
	if err != nil {
		return models.InventoryItem{}, err
	}
	return item, nil
}

func (r *InventoryRepoPostgres) DeleteInventoryItem(id string) error {
	_, err := r.db.Exec(`DELETE FROM inventory WHERE ingredient_id = $1`, id)
	return err
}
