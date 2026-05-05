/*
REFERENCES

Go Database / SQL
- Go database/sql package:
  https://pkg.go.dev/database/sql
- Go querying for data:
  https://go.dev/doc/database/querying
- Go accessing a relational database tutorial:
  https://go.dev/doc/tutorial/database-access

Go Standard Library Helpers
- Go slices package:
  https://pkg.go.dev/slices
- Go strings package:
  https://pkg.go.dev/strings
- Go unicode package:
  https://pkg.go.dev/unicode
- Go cmp package:
  https://pkg.go.dev/cmp

MySQL
- MySQL Documentation:
  https://dev.mysql.com/doc/
*/

package db

import (
	searchlogic "backend/handlers/search_logic"
	"backend/models"
	"cmp"
	"database/sql"
	"fmt"
	"log"
	"slices"
	"strings"
	"unicode"
)

// DEBUG
// To which degree you wish the output to be printed
// 0 or less - no debug logging whatsoever
// 1
const DEBUG_STRENGTH = 0

// Following functions are for user related database queries

// Queries the database to create a user with the information in request with selected db connection
// Returns the created user via the a pointer to the user struct and any error that occurs
func CreateUser(db *sql.DB, req models.CreateUserRequest) (*models.User, error) {

	// Adds new user to database by executing an insert statement with info from the request
	result, err := db.Exec(
		`INSERT INTO Users (email, password_hash, first_name, last_name, last_known_lat, last_known_lon) 
		VALUES (?, ?, ?, ?, ?, ?)`,
		req.Email, req.PasswordHash, req.FirstName, req.LastName, req.LastKnownLat, req.LastKnownLon,
	)

	if err != nil {
		return nil, fmt.Errorf("CreateUser: %v", err)
	}

	// Get the generated ID of the new user
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("CreateUser: %v", err)
	}

	// Return the created user by calling function to get user by ID
	return GetUserByID(db, id)
}

// Queries the database to get all users, takes in db connection
// Returns list of users and if any errors
func GetAllUsers(db *sql.DB) ([]models.User, error) {

	// Get all users
	rows, err := db.Query("SELECT id, email, password_hash, first_name, last_name, last_known_lat, last_known_lon, created_at FROM Users")
	if err != nil {
		return nil, fmt.Errorf("GetAllUsers: %v", err)
	}
	// Close connection to database when done with query
	defer rows.Close()

	// Initialize list of users, each user is a struct from model of User
	var users []models.User
	// Go through each row and append to the list of users
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName, &user.LastKnownLat, &user.LastKnownLon, &user.CreatedAt); err != nil {
			return nil, fmt.Errorf("GetAllUsers: %v", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetAllUsers: %v", err)
	}

	// Return list of users
	return users, nil
}

// Queries the database to get a user by their ID, takes in db connection and the ID of the user to get
// Returns the user by a pointer to the User struct and any errors
func GetUserByID(db *sql.DB, id int64) (*models.User, error) {
	// The user will be in the form of the User struct
	var user models.User

	// Query for the selected user by ID, when found put result in the user struct
	err := db.QueryRow("SELECT id, email, password_hash, first_name, last_name, last_known_lat, last_known_lon, created_at FROM Users WHERE id = ?", id).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName, &user.LastKnownLat, &user.LastKnownLon, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No user found with the given ID
		}
		return nil, fmt.Errorf("GetUserByID: %v", err)
	}

	// Return the user
	return &user, nil
}

// Queries the database to get a user's allergens by their user ID
// Returns the list of allergens and any errors
func GetUserAllergensByID(db *sql.DB, userID int64) ([]models.UserAllergy, error) {
	// Get all allergens for the user by user ID
	rows, err := db.Query("SELECT id, user_id, allergen_name FROM User_Allergies WHERE user_id = ?", userID)
	if err != nil {
		return nil, fmt.Errorf("GetUserAllergensByID: %v", err)
	}

	// Close connection to database when done with query
	defer rows.Close()

	// Initialize list of user allergens, each allergen is a struct from model of UserAllergy
	var allergens []models.UserAllergy
	// Go through each row and append to the list of allergens
	for rows.Next() {
		var allergen models.UserAllergy
		if err := rows.Scan(&allergen.ID, &allergen.UserID, &allergen.AllergenName); err != nil {
			return nil, fmt.Errorf("GetUserAllergensByID: %v", err)
		}
		allergens = append(allergens, allergen)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetUserAllergensByID: %v", err)
	}

	// Return list of allergens
	return allergens, nil
}

// Queries the database to get a user by their email, takes in db connection and the email of the user to get
// Returns the user by a pointer to the User struct and any errors
func GetUserByEmail(db *sql.DB, email string) (*models.User, error) {
	// The user will be in the form of the User struct
	var user models.User

	// Query for the selected user by email, when found put result in the user struct
	err := db.QueryRow("SELECT id, email, password_hash, first_name, last_name, last_known_lat, last_known_lon, created_at FROM Users WHERE email = ?", email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName, &user.LastKnownLat, &user.LastKnownLon, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No user found with the given email
		}
		return nil, fmt.Errorf("GetUserByEmail: %v", err)
	}

	// Return the user
	return &user, nil
}

// Queries the database to update a user by their ID
// Takes in the db connection, the ID, and the requested change of information
// Returns the updated user by a pointer to the User struct and errors
func UpdateUser(db *sql.DB, id int64, req models.CreateUserRequest) (*models.User, error) {
	// Get the selected user by ID, ensuring they exist before querying the database to update
	existingUser, err := GetUserByID(db, id)
	if err != nil {
		return nil, fmt.Errorf("UpdateUser: %v", err)
	}

	// If the user is not in database
	if existingUser == nil {
		return nil, fmt.Errorf("UpdateUser: user with id %d not found", id)
	}

	// Update the user by executing an update statement with the new information
	_, err = db.Exec(
		`UPDATE Users SET email = ?, password_hash = ?, first_name = ?, last_name = ?, last_known_lat = ?, last_known_lon = ? WHERE id = ?`,
		req.Email, req.PasswordHash, req.FirstName, req.LastName, req.LastKnownLat, req.LastKnownLon, id,
	)

	if err != nil {
		return nil, fmt.Errorf("UpdateUser: %v", err)
	}

	// Return the updated user
	return GetUserByID(db, id)
}

// Queries the database to update a user's allergens by their user ID
// Returns any errors
func UpdateUserAllergens(db *sql.DB, userID int64, allergens []models.UserAllergy) error {
	// Check if user exists before updating allergens
	existingUser, err := GetUserByID(db, userID)
	if err != nil {
		return fmt.Errorf("UpdateUserAllergens: %v", err)
	}

	// If user is not in database
	if existingUser == nil {
		return fmt.Errorf("UpdateUserAllergens: user with id %d not found", userID)
	}

	// Delete pre-existing allergens so we can just replace with a new list
	_, err = db.Exec(
		`DELETE FROM User_Allergies WHERE user_id = ?`,
		userID,
	)
	if err != nil {
		return fmt.Errorf("UpdateUserAllergens: %v", err)
	}

	// For each allergen in the list, insert it into the database corresponding to the user ID
	for _, allergen := range allergens {
		_, err = db.Exec(
			`INSERT INTO User_Allergies (user_id, allergen_name) VALUES (?, ?)`,
			userID, allergen.AllergenName,
		)
		if err != nil {
			return fmt.Errorf("UpdateUserAllergens: %v", err)
		}
	}

	return nil
}

// Queries the database to delete a user by selected ID, takes db connection and id
func DeleteUser(db *sql.DB, id int64) error {
	// Query the database to delete the user by ID
	result, err := db.Exec("DELETE FROM Users WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("DeleteUser: %v", err)
	}

	// Check if the rows were affected, so if a user was actually deleted
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("DeleteUser: %v", err)
	}
	// User was not found, since no row was deleted with the given ID
	if n == 0 {
		return fmt.Errorf("DeleteUser: user with id %d not found", id)
	}
	return nil
}

// Queries the database to get all restaurants that have menu items that match parameters, takes in db connection
// Returns list of restaurants and if any errors
func GetAllRestaurants(db *sql.DB, item string) ([]models.Restaurant, error) {

	// Get all restaurants that have the item in their menu, by using a join the link menu item and restaurant id,
	// and match menu item to then return list of restaurants
	rows, err := db.Query(`SELECT DISTINCT Restaurants.id, Restaurants.place_id, Restaurants.name, Restaurants.address, Restaurants.latitude, Restaurants.longitude
							FROM Restaurants
							JOIN Menu_Items menuItems ON Restaurants.id = menuItems.restaurant_id
							WHERE menuItems.item_name LIKE ?`, "%"+item+"%")
	if err != nil {
		return nil, fmt.Errorf("GetAllRestaurants: %v", err)
	}
	// Close connection to database when done with query
	defer rows.Close()

	// Initialize list of restaurants, each restaurant is a struct from model of Restaurant
	var restaurants []models.Restaurant
	// Go through each row and append to the list of restaurants
	for rows.Next() {
		var restaurant models.Restaurant
		if err := rows.Scan(&restaurant.ID, &restaurant.PlaceID, &restaurant.Name, &restaurant.Address, &restaurant.Latitude, &restaurant.Longitude); err != nil {
			return nil, fmt.Errorf("GetAllRestaurants: %v", err)
		}
		restaurants = append(restaurants, restaurant)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetAllRestaurants: %v", err)
	}

	// Return list of restaurants
	return restaurants, nil
}

// Queries the database to get a restaurant by their ID, takes in db connection and the ID of the restaurant to get
// Returns the restaurant by a pointer to the Restaurant struct and any errors
func GetRestaurantByID(db *sql.DB, id int64) (*models.Restaurant, error) {
	// The restaurant will be in the form of the Restaurant struct
	var restaurant models.Restaurant

	// Query for the selected restaurant by ID, when found put result in the restaurant struct
	err := db.QueryRow("SELECT id, place_id, name, address, latitude, longitude, website_url FROM Restaurants WHERE id = ?", id).
		Scan(&restaurant.ID, &restaurant.PlaceID, &restaurant.Name, &restaurant.Address, &restaurant.Latitude, &restaurant.Longitude, &restaurant.WebsiteURL)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No restaurant found with the given ID
		}
		return nil, fmt.Errorf("GetRestaurantByID: %v", err)
	}

	// Return the restaurant
	return &restaurant, nil
}

// Queries the database to search restaurants/menu items for the map/results page
func SearchRestaurants(db *sql.DB, item string, maxDistance, maxPrice, lat, lon *float64, allergens []string) ([]models.SearchResult, error) {

	// Validates and formats the string for security and easier parsing
	item = strings.ToValidUTF8(item, "")

	item = strings.Join(strings.FieldsFunc(item, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsSpace(r) || r == '-')
	}), "")

	item = strings.ToLower(item)

	// Get allergens (by profile data or search query)
	newAllergens, newRestrictions := searchlogic.GetAllergensFromSearch(&item)

	// Get scoring weights by parsing search terms
	score_weights, err := searchlogic.GetWeights(&item)
	if err != nil {
		fmt.Printf("Failed to get score weights\n")
		return nil, err
	}

	// This formula estimates miles between the user and the restaurant using latitude/longitude.
	distanceExpr := `
		(3959 * ACOS(
			COS(RADIANS(?)) * COS(RADIANS(r.latitude)) *
			COS(RADIANS(r.longitude) - RADIANS(?)) +
			SIN(RADIANS(?)) * SIN(RADIANS(r.latitude))
		))
	`
	// Separate the dietary restrictions from the allergen list for database since they are stored differently
	// Also, since dietary restrictions should be included in the query result
	// And allergens should be excluded, lactose intolerance and gluten free should be stored in the allergens list
	dietaryRestrictions := []string{}
	updatedAllergens := []string{}
	for i := range allergens {
		// Check if the allergen is a dietary restriction, if so add to dietary restriction list (These should be included in the search result)
		// Otherwise, add to updated allergen list
		if allergens[i] == "Pescatarian" ||
			allergens[i] == "Vegan" ||
			allergens[i] == "Vegetarian" {
			newRestrictions = slices.DeleteFunc(newRestrictions, func(a string) bool { return a == allergens[i] })
			dietaryRestrictions = append(dietaryRestrictions, allergens[i])
		} else {
			newAllergens = slices.DeleteFunc(newAllergens, func(a string) bool { return a == allergens[i] })
			// Check if the allergen is lactose intolerant or gluten free
			// These should be changed to dairy and gluten, since they should be treated as allergens to exclude from search results
			if allergens[i] == "LactoseIntolerant" {
				updatedAllergens = append(updatedAllergens, "Dairy")
			} else if allergens[i] == "GlutenFree" {
				updatedAllergens = append(updatedAllergens, "Gluten")
			} else {
				updatedAllergens = append(updatedAllergens, allergens[i])
			}
		}
	}

	// Add new allergens
	updatedAllergens = slices.Concat(updatedAllergens, newAllergens)
	dietaryRestrictions = slices.Concat(dietaryRestrictions, newRestrictions)

	// Gets allergens in a format that can be added to the search query
	allergenFilter := ""
	if len(updatedAllergens) > 0 {
		placeholders := strings.Repeat("?,", len(updatedAllergens)-1) + "?" // Repeat the SQL placeholder "?," for each allergen in allergens list and add just "?" at the end
		// Use and not exists to exclude items that have the identified allergens
		// From the list of allergens
		allergenFilter = fmt.Sprintf(`
			AND NOT EXISTS (
				SELECT 1
				FROM Item_Allergens allergenItem
				WHERE allergenItem.item_id = mi.id
				AND allergenItem.allergen_name IN (%s)
			)
		`, placeholders) // This is the filter that will account for allergens in the SQL query
	}
	// Gets dietary restrictions in a format that can be added to the search query
	dietaryFilter := ""
	if len(dietaryRestrictions) > 0 {
		placeholders := strings.Repeat("?,", len(dietaryRestrictions)-1) + "?"
		// Use exists to only include items that have the identified dietary restrictions
		dietaryFilter = fmt.Sprintf(`
			AND EXISTS (
				SELECT 1
				FROM Item_Dietary_Tags dietaryItem
				WHERE dietaryItem.item_id = mi.id
				AND dietaryItem.tag_name IN (%s)
			)
		`, placeholders)
	}

	// Clean input text
	item = strings.Join(strings.FieldsFunc(item, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsSpace(r))
	}), "")

	string_splits := strings.Split(item, " ")
	string_splits = slices.DeleteFunc(string_splits, func(s string) bool { return s == "" })
	//log.Printf("Splits: %v\n", string_splits)
	item = strings.Join(string_splits, " ")

	//log.Printf("Final string: %s\n", item)

	itemLike := "%" + item + "%"

	// Perform database query on new item
	query := fmt.Sprintf(`
		SELECT
			r.id,
			r.place_id,
			r.name,
			r.address,
			r.latitude,
			r.longitude,
			COALESCE(r.website_url, '') AS website_url,
			mi.id,
			mi.item_name,
			COALESCE(mi.price, '') AS price,
			COALESCE(mi.description, '') AS description,
			COALESCE((
				SELECT GROUP_CONCAT(DISTINCT ia.allergen_name ORDER BY ia.allergen_name SEPARATOR '|')
				FROM Item_Allergens ia
				WHERE ia.item_id = mi.id
			), '') AS allergens,
			COALESCE((
				SELECT GROUP_CONCAT(DISTINCT idt.tag_name ORDER BY idt.tag_name SEPARATOR '|')
				FROM Item_Dietary_Tags idt
				WHERE idt.item_id = mi.id
			), '') AS dietary_tags,
			CASE
				WHEN ? IS NOT NULL AND ? IS NOT NULL THEN %s
				ELSE NULL
			END AS distance_miles,
			0 AS match_score
		FROM Restaurants r
		JOIN Menu_Items mi ON r.id = mi.restaurant_id
		WHERE LOWER(mi.item_name) LIKE LOWER(?)
		  AND (
				? IS NULL OR COALESCE(
					CAST(NULLIF(REGEXP_REPLACE(mi.price, '[^0-9.]', ''), '') AS DECIMAL(10,2)),
					0
				) <= ?
		  )
		  AND (
				? IS NULL OR ? IS NULL OR %s <= ?
		  )
		  %s
		  %s
		ORDER BY r.name ASC
	`, distanceExpr, distanceExpr, allergenFilter, dietaryFilter)

	args := []any{
		lat, lon, // CASE WHEN ? IS NOT NULL AND ? IS NOT NULL
		lat, lon, lat, // distance expression in SELECT
		itemLike,           // WHERE clause for item
		maxPrice, maxPrice, // optional price filter
		lat, lon, // check if user location exists
		lat, lon, lat, // distance expression in WHERE
		maxDistance, // optional distance filter
	}

	for _, allergen := range updatedAllergens {
		args = append(args, allergen) // Add each allergen to list of arguments
	}
	for _, restriction := range dietaryRestrictions {
		args = append(args, restriction) // Add each dietary restriction to list of arguments
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("SearchRestaurants: %v", err)
	}
	defer rows.Close()

	var results []models.SearchResult

	for rows.Next() {
		var result models.SearchResult
		var allergensRaw string
		var tagsRaw string
		var distance sql.NullFloat64

		if err := rows.Scan(
			&result.RestaurantID,
			&result.PlaceID,
			&result.Name,
			&result.Address,
			&result.Latitude,
			&result.Longitude,
			&result.WebsiteURL,
			&result.MenuItemID,
			&result.MatchedItem,
			&result.Price,
			&result.Description,
			&allergensRaw,
			&tagsRaw,
			&distance,
			&result.MatchScore,
		); err != nil {
			return nil, fmt.Errorf("SearchRestaurants scan: %v", err)
		}

		// Turn the pipe-separated database text into normal string arrays for the frontend.
		if allergensRaw != "" {
			result.Allergens = strings.Split(allergensRaw, "|")
		} else {
			result.Allergens = []string{}
		}

		if tagsRaw != "" {
			result.DietaryTags = strings.Split(tagsRaw, "|")
		} else {
			result.DietaryTags = []string{}
		}

		if distance.Valid {
			d := distance.Float64
			result.DistanceMiles = &d
		} else {
			missing := -1.0
			result.DistanceMiles = &missing
		}

		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("SearchRestaurants rows: %v", err)
	}

	// Check if we found anything
	if len(results) <= 0 {
		return []models.SearchResult{}, nil
	}

	// Since default is distance = 1 if nothing was indicated, both weights are one when score_weights[0] == score_weights[1]
	if score_weights[0] == score_weights[1] {
		// Sort by
		err = searchlogic.SetScores(&results, &score_weights)
		if err != nil {
			fmt.Printf("Error in setting scores: %v\n", err)
			return nil, err
		}
	}

	// Score weights may have changed; reassess if score sorting is desired
	// https://www.reddit.com/r/golang/comments/1fnyydy/anyone_knows_how_can_go_sort_struct_by_multiple/
	if score_weights[0] == score_weights[1] {
		slices.SortStableFunc(results, func(a, b models.SearchResult) int {
			return -cmp.Compare(a.MatchScore, b.MatchScore)
		})
	} else if score_weights[1] == 1 {
		slices.SortStableFunc(results, func(a, b models.SearchResult) int {
			var a_price, b_price float64
			a_price, err = searchlogic.ParseDollarValue(a.Price)
			if a_price < 0 || err != nil {
				return 1
			}
			b_price, err = searchlogic.ParseDollarValue(b.Price)
			if b_price < 0 || err != nil {
				return -1
			}
			return cmp.Compare(a_price, b_price)
		})
	} else {
		slices.SortStableFunc(results, func(a, b models.SearchResult) int {
			if *a.DistanceMiles < 0 {
				return 1
			}
			if *b.DistanceMiles < 0 {
				return -1
			}
			return cmp.Compare(*a.DistanceMiles, *b.DistanceMiles)
		})
	}

	// Display results in terminal (for debugging)
	if DEBUG_STRENGTH > 0 {
		log.Printf("All done\n\n")
		log.Printf("Searched String: %v\n", item)
		log.Printf("Allergens: %v\n", updatedAllergens)
		log.Printf("Dietary Restrictions: %v\n", dietaryRestrictions)
	}
	if DEBUG_STRENGTH > 1 {
		log.Printf("Filtered Results:\n")
		for i, r := range results {
			log.Printf("[Rank %d] Name: %s, Distance: %g, Price: %s, Score: %g\n", i, r.Name, *r.DistanceMiles, r.Price, r.MatchScore)
		}
	}

	return results, nil
}
