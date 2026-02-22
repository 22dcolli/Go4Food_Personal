package handlers

import (
	"database/sql"
	"fmt"

	"backend/models"
)

func GetRestaurants(name string, db *sql.DB) ([]models.MenuItem, error) {

	var items []models.MenuItem

	// Query the database for items that match
	rows, err := db.Query("SELECT id, restaurant_id, item_name, COALESCE(price, ''), COALESCE(description, '') FROM Menu_Items WHERE item_name LIKE ?", "%"+name+"%")
	if err != nil {
		return nil, fmt.Errorf("getRestaurants %q: %v", name, err)
	}
	defer rows.Close()

	// Go through results and add them to the list of items
	for rows.Next() {
		var item models.MenuItem
		if err := rows.Scan(&item.ID, &item.RestaurantID, &item.ItemName, &item.Price, &item.Description); err != nil {
			return nil, fmt.Errorf("getRestaurants %q: %v", name, err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("getRestaurants %q: %v", name, err)
	}

	// Return the list of items and any error that occurred
	return items, nil
}
